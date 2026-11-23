package discovery

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	v1 "server/api/discovery/v1"
	"server/internal/consts"
	"server/internal/service"
)

type sDiscovery struct{}

func init() { service.RegisterDiscovery(&sDiscovery{}) }
func (s *sDiscovery) Users(ctx context.Context, req *v1.UsersReq) (*v1.UsersRes, error) {
	return nil, gerror.NewCode(consts.ErrNotImplemented)
}
