package logic

import (
	_ "server/internal/logic/admin"
	_ "server/internal/logic/auth"
	_ "server/internal/logic/blacklist"
	_ "server/internal/logic/discovery"
	_ "server/internal/logic/im"
	_ "server/internal/logic/invitation"
	_ "server/internal/logic/location"
	_ "server/internal/logic/media"
	_ "server/internal/logic/moment"
	_ "server/internal/logic/pay"
	_ "server/internal/logic/report"
	_ "server/internal/logic/user"
	_ "server/internal/logic/verify"
	_ "server/internal/logic/vip"
	_ "server/internal/pkg/runtimecfg"

	_ "server/internal/logic/config"
	_ "server/internal/logic/health"
)
