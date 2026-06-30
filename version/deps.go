package version

// Dependency versions
const (
	DefaultGoVersion  = "1.25"
	GinVersion        = "v1.12.0"
	UUIDVersion       = "v1.6.0"
	EntVersion        = "v0.14.6"
	GormVersion       = "v1.31.2"
	MongoVersion      = "v2.7.0"
	LogrusVersion     = "v1.9.4"
	OtelVersion       = "v1.44.0"
)

// NcoreVersion returns the released version for a ncore module.
func NcoreVersion(module string) string {
	if version, ok := ncoreVersions[module]; ok {
		return version
	}
	return "v0.2.3"
}

var ncoreVersions = map[string]string{
	"github.com/ncobase/ncore/config":             "v0.2.5",
	"github.com/ncobase/ncore/consts":             "v0.2.3",
	"github.com/ncobase/ncore/ctxutil":            "v0.2.5",
	"github.com/ncobase/ncore/ctxutil/email":      "v0.2.5",
	"github.com/ncobase/ncore/ctxutil/storage":    "v0.2.5",
	"github.com/ncobase/ncore/data":               "v0.2.4",
	"github.com/ncobase/ncore/data/cache":         "v0.2.3",
	"github.com/ncobase/ncore/data/elasticsearch": "v0.2.3",
	"github.com/ncobase/ncore/data/kafka":         "v0.2.3",
	"github.com/ncobase/ncore/data/meilisearch":   "v0.2.3",
	"github.com/ncobase/ncore/data/mongodb":       "v0.2.3",
	"github.com/ncobase/ncore/data/mysql":         "v0.2.3",
	"github.com/ncobase/ncore/data/opensearch":    "v0.2.3",
	"github.com/ncobase/ncore/data/postgres":      "v0.2.3",
	"github.com/ncobase/ncore/data/rabbitmq":      "v0.2.3",
	"github.com/ncobase/ncore/data/redis":         "v0.2.3",
	"github.com/ncobase/ncore/data/sqlite":        "v0.2.3",
	"github.com/ncobase/ncore/ecode":              "v0.2.3",
	"github.com/ncobase/ncore/extension":          "v0.2.5",
	"github.com/ncobase/ncore/logging":            "v0.2.5",
	"github.com/ncobase/ncore/logging/sentry":     "v0.2.5",
	"github.com/ncobase/ncore/logging/tracing":    "v0.2.5",
	"github.com/ncobase/ncore/net":                "v0.2.3",
	"github.com/ncobase/ncore/oss":                "v0.2.5",
	"github.com/ncobase/ncore/oss/aliyun":         "v0.2.5",
	"github.com/ncobase/ncore/oss/azure":          "v0.2.5",
	"github.com/ncobase/ncore/oss/gcs":            "v0.2.5",
	"github.com/ncobase/ncore/oss/minio":          "v0.2.5",
	"github.com/ncobase/ncore/oss/qiniu":          "v0.2.5",
	"github.com/ncobase/ncore/oss/s3":             "v0.2.5",
	"github.com/ncobase/ncore/oss/synology":       "v0.2.5",
	"github.com/ncobase/ncore/oss/tencent":        "v0.2.5",
	"github.com/ncobase/ncore/security":           "v0.2.5",
	"github.com/ncobase/ncore/utils":              "v0.2.3",
	"github.com/ncobase/ncore/validation":         "v0.2.3",
}
