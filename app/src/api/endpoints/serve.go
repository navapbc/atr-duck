package endpoints

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"strings"
	"time"

	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/base"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/constants"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/metabase"
	"github.com/CMSgov/cdap/terraform/services/121-its-log/app/src/api/internal/types"
	"github.com/gin-contrib/cors"
	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"github.com/jellydator/ttlcache/v3"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// Only used from the export module
var snapshotCache *ttlcache.Cache[string, int64] = ttlcache.New[string, int64](
	ttlcache.WithTTL[string, int64](constants.SNAPSHOTCACHE_MINUTES*time.Minute),
	// Don't refresh the delay... this is a 24h cache from time of creation,
	// not a rolling 24h cache from every touch.
	ttlcache.WithDisableTouchOnHit[string, int64](),
)

func SetupRouter(params types.ServeParams) *gin.Engine {
	buffer_length := viper.GetInt("buffer.length")
	buffer_flushwaitsec := viper.GetInt("buffer.flushwaitsec")
	log.Printf("buffer length: %d flushwaitsec: %d\n", buffer_length, buffer_flushwaitsec)

	engine := PourGin()
	if params.Mode == "debug" {
		go func() {
			log.Println(http.ListenAndServe("0.0.0.0:6060", nil))
		}()
	}

	return engine
}

func Serve(params types.ServeParams) {
	engine := SetupRouter(params)
	err := base.SetupValidators()
	if err != nil {
		zap.L().Error("validator setup failure", zap.Error(err))
		panic("could not setup json validators")
	}
	host := viper.GetString("serve.host")
	port := viper.GetString("serve.port")

	// Start the snapshot timeout cache
	go snapshotCache.Start()
	defer snapshotCache.Stop()

	// Use a global reference to databases
	metabase.UsingLocal = false

	_ = engine.Run(fmt.Sprintf("%s:%s", host, port))
}

func PourGin() *gin.Engine {
	router := gin.Default()

	// We may want production mode.
	// This is configured via the environment
	if viper.GetString("ginmode") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// See https://gin-gonic.com/en/docs/deployment/
	router.SetTrustedProxies(strings.Split(viper.GetString("proxies"), ","))

	log.Println("Setting default CORS handling")
	router.Use(cors.New(cors.Config{
		AllowMethods:     []string{"PUT", "GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "X-Api-Key"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowAllOrigins:  true,
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// https://github.com/gin-contrib/zap?tab=readme-ov-file#example
	router.Use(ginzap.Ginzap(zap.L(), time.RFC3339, true))

	apiV1 := router.Group("/v1")

	addMetadataEndpoints(apiV1)
	addATREndpoints(apiV1)

	return router
}

// METADATA ENDPOINTS
func addMetadataEndpoints(rG *gin.RouterGroup) {
	// The healthcheck is a public endpoint
	rG.GET(METADATA_HEALTH, func(c *gin.Context) {
		StatusOk(c, base.StatusHealthy)
	})

	// The status endpoint provides server data, and needs a valid key
	// https://github.com/appleboy/gin-status-api
	auth_adminV1 := rG.Group("/")
	permissions := []types.PermissionType{
		constants.Admin,
		constants.Log,
		constants.ReadOnly,
		constants.Test,
	}
	auth_adminV1.Use(AuthMiddleWare(permissions))
}

// ATR ENDPOINTS
func addATREndpoints(rG *gin.RouterGroup) {
	auth_adminV1 := rG.Group("/")
	permissions := []types.PermissionType{constants.Admin, constants.Test}
	auth_adminV1.Use(AuthMiddleWare(permissions))

	auth_adminV1.POST(CREATE_GROUP, CreateGroup)
	auth_adminV1.POST(ADD_MEMBER, AddMember)
	auth_adminV1.POST(DELETE_MEMBER, DeleteMember)
	auth_adminV1.POST(DAVINCI_EXPORT, DaVinciExport)
	auth_adminV1.PUT(UPDATE_LIST, ListReplaceWholesale)
	auth_adminV1.PATCH(UPDATE_LIST, ListBulkAdd)
	auth_adminV1.DELETE(UPDATE_LIST, ListBulkDelete)

	auth_adminV1.GET(JOB_STATUS, CheckJobStatus)
}
