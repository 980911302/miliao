package integration_test

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/stretchr/testify/require"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMigrationRoundTripAndConstraints(t *testing.T) {
	if os.Getenv("POSTGRES_USER") == "" {
		t.Skip("run make check with deploy/.env")
	}
	ctx := context.Background()
	host, port := os.Getenv("POSTGRES_HOST"), os.Getenv("POSTGRES_PORT")
	if host == "" {
		host = "127.0.0.1"
	}
	if port == "" {
		port = "5432"
	}
	u := url.URL{Scheme: "postgres", Host: net.JoinHostPort(host, port), User: url.UserPassword(os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD")), Path: "/" + os.Getenv("POSTGRES_DB"), RawQuery: "sslmode=disable"}
	db, e := sql.Open("postgres", u.String())
	require.NoError(t, e)
	defer func() { require.NoError(t, db.Close()) }()
	tx, e := db.BeginTx(ctx, nil)
	require.NoError(t, e)
	defer func() { _ = tx.Rollback() }()
	schema := fmt.Sprintf("it_schema_%d", time.Now().UnixNano())
	_, e = tx.ExecContext(ctx, "CREATE SCHEMA "+schema)
	require.NoError(t, e)
	_, e = tx.ExecContext(ctx, "SET LOCAL search_path TO "+schema)
	require.NoError(t, e)
	raw, e := os.ReadFile("../../migrations/00001_phase1.sql")
	require.NoError(t, e)
	parts := strings.Split(string(raw), "-- +goose Down")
	require.Len(t, parts, 2)
	_, e = tx.ExecContext(ctx, parts[0])
	require.NoError(t, e)
	var tables int
	require.NoError(t, tx.QueryRowContext(ctx, "SELECT count(*) FROM information_schema.tables WHERE table_schema=$1", schema).Scan(&tables))
	require.Equal(t, 30, tables)
	run := func(query string) { _, e = tx.ExecContext(ctx, query); require.NoError(t, e) }
	run(`INSERT INTO users(id,phone,password_hash) VALUES(1,'13900000001','fixture'),(2,'13900000002','fixture')`)
	run(`INSERT INTO vip_products(id,tier,name,price_fen,months,is_permanent,pay_quantity,huawei_product_id) VALUES(1,'vip','永久套餐',100,0,true,999,'test.forever')`)
	run(`UPDATE vip_products SET pay_quantity=pay_quantity+1 WHERE id=1`)
	var permanent bool
	require.NoError(t, tx.QueryRowContext(ctx, `SELECT is_permanent FROM vip_products WHERE id=1`).Scan(&permanent))
	require.True(t, permanent)
	run(`INSERT INTO orders(order_no,user_id,product_id,channel,price_fen,tier,months,is_permanent,transaction_no,status,paid_at) VALUES('one',1,1,'huawei_iap',100,'vip',0,true,'global-transaction','paid',now())`)
	reject := func(query string) {
		run("SAVEPOINT expected_failure")
		_, e = tx.ExecContext(ctx, query)
		require.Error(t, e)
		run("ROLLBACK TO SAVEPOINT expected_failure")
		run("RELEASE SAVEPOINT expected_failure")
	}
	reject(`INSERT INTO orders(order_no,user_id,product_id,channel,price_fen,tier,months,is_permanent,transaction_no,status,paid_at) VALUES('two',2,1,'alipay',100,'vip',0,true,'global-transaction','paid',now())`)
	reject(`INSERT INTO vip_products(tier,name,price_fen,months,is_permanent,huawei_product_id) VALUES('vip','非法零周期',100,0,false,'test.invalid')`)
	reject(`INSERT INTO blacklist(user_id,target_user_id) VALUES(1,1)`)
	run(`INSERT INTO blacklist(user_id,target_user_id) VALUES(1,2)`)
	reject(`INSERT INTO blacklist(user_id,target_user_id) VALUES(1,2)`)
	run(`INSERT INTO user_locations(user_id,latitude,longitude,city) VALUES(1,0,0,'测试城市')`)
	reject(`INSERT INTO user_locations(user_id,latitude,longitude,city) VALUES(1,0,0,'其他城市')`)
	reject(`UPDATE vip_tier_configs SET chat_quota=-1 WHERE tier='vip'`)
	run(`INSERT INTO user_memberships(user_id,tier,expires_at) VALUES(1,'vip',now()+interval '1 month'),(1,'svip',now()+interval '1 year')`)
	run(`INSERT INTO im_messages(conv_id,from_user_id,to_user_id,client_msg_id,content) VALUES('1_2',1,2,'retry-id','测试消息')`)
	reject(`INSERT INTO im_messages(conv_id,from_user_id,to_user_id,client_msg_id,content) VALUES('1_2',1,2,'retry-id','重试消息')`)
	raw2, e := os.ReadFile("../../migrations/00002_phase2.sql")
	require.NoError(t, e)
	parts2 := strings.Split(string(raw2), "-- +goose Down")
	require.Len(t, parts2, 2)
	_, e = tx.ExecContext(ctx, parts2[0])
	require.NoError(t, e)
	run(`INSERT INTO vip_daily_usage(user_id,usage_date,wechat_granted) VALUES(1,'2026-11-24',1)`)
	reject(`INSERT INTO vip_daily_usage(user_id,usage_date,wechat_granted) VALUES(2,'2026-11-24',-1)`)
	_, e = tx.ExecContext(ctx, parts2[1])
	require.NoError(t, e)
	_, e = tx.ExecContext(ctx, parts[1])
	require.NoError(t, e)
	require.NoError(t, tx.QueryRowContext(ctx, "SELECT count(*) FROM information_schema.tables WHERE table_schema=$1", schema).Scan(&tables))
	require.Zero(t, tables)
}
