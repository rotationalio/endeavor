package server

import (
	"encoding/json"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func UseFixtures(conf config.FixturesConfig, path string, htmlName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			data []byte
			err  error
		)

		if !conf.Enabled {
			c.Next()
			return
		}

		if data, err = os.ReadFile(path); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, api.Reply{Success: false, Error: "could not read fixture"})
			return
		}

		switch path {
		case conf.UsageMetrics:
			out := &api.UsageMetrics{}
			if err = json.Unmarshal(data, out); err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, api.Reply{Success: false, Error: "could not unmarshal usage metrics fixture"})
				return
			}

			c.Negotiate(http.StatusOK, gin.Negotiate{
				Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
				Data:     out,
				HTMLName: htmlName,
				HTMLData: scene.New(c).WithAPIData(out),
			})
			c.Abort()
			return
		case conf.UsageActivity:
			var (
				charts map[string]*api.ChartData
				out    *api.ChartData
				ok     bool
			)
			if err = json.Unmarshal(data, &charts); err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, api.Reply{Success: false, Error: "could not unmarshal usage activity fixture"})
				return
			}

			if out, ok = charts[c.Query("metric")]; !ok {
				c.AbortWithStatusJSON(http.StatusNotFound, api.Reply{Success: false, Error: "usage activity not found"})
				return
			}

			c.Negotiate(http.StatusOK, gin.Negotiate{
				Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
				Data:     out,
				HTMLName: htmlName,
				HTMLData: scene.New(c).WithAPIData(out),
			})
			c.Abort()
			return
		default:
			c.AbortWithStatusJSON(http.StatusNotFound, api.Reply{Success: false, Error: "fixture not found"})
			return
		}
	}
}
