package freecache

import (
	"context"
	"net/http"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/hertz-contrib/cache"
	"github.com/hertz-contrib/cache/persist"
)

func main() {
	h := server.New()
	freecacheStore := persist.NewFreeCacheStore(10 * 1024 * 1024)
	h.Use(cache.NewCacheByRequestURI(freecacheStore, 2*time.Second))
	h.GET("/hello", func(ctx context.Context, c *app.RequestContext) {
		c.String(http.StatusOK, "hello world")
	})
	h.Spin()
}
