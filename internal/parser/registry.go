package parser

type Level string

const (
	LevelSoftwareSystem Level = "Software System"
	LevelContainer      Level = "Container"
)

type Category string

const (
	CatDatabase      Category = "Database"
	CatMessageBroker Category = "Message broker"
	CatCache         Category = "Cache"
	CatExternalAPI   Category = "External API"
	CatCloudProvider Category = "Cloud Provider"
)

type DependencyMetadata struct {
	Name       string
	Technology string
	Level
	Category
}

var Registry = map[string]DependencyMetadata{
	// Базы данных (обычно это Container на C2)
	"database/sql":                {"Relational Database", "SQL", LevelContainer, CatDatabase},
	"github.com/go-ozzo/ozzo-dbx": {"Relational Database", "SQL", LevelContainer, CatDatabase},
	"github.com/lib/pq":           {"PostgreSQL", "Postgres Driver", LevelContainer, CatDatabase},
	"github.com/jackc/pgx/v5":     {"PostgreSQL", "pgx Driver", LevelContainer, CatDatabase},
	"gorm.io/gorm":                {"Database", "GORM", LevelContainer, CatDatabase},
	"go.mongodb.org/mongo-driver": {"MongoDB", "MongoDB Protocol", LevelContainer, CatDatabase},

	// Брокеры и очереди (Container)
	"github.com/streadway/amqp":     {"RabbitMQ", "AMQP", LevelContainer, CatMessageBroker},
	"github.com/segmentio/kafka-go": {"Kafka", "Kafka Protocol", LevelContainer, CatMessageBroker},

	// Кэш (Container)
	"github.com/redis/go-redis/v9": {"Redis", "Redis Protocol", LevelContainer, CatCache},

	// Внешние системы (обычно это Software System на C1)
	"net/http":               {"External API", "HTTP/JSON", LevelSoftwareSystem, CatExternalAPI},
	"google.golang.org/grpc": {"gRPC Service", "gRPC", LevelSoftwareSystem, CatExternalAPI},

	// Облака (Software System)
	"github.com/aws/aws-sdk-go-v2": {"AWS", "AWS SDK", LevelSoftwareSystem, CatCloudProvider},
}

func findDependency(pkgPath string) (DependencyMetadata, bool) {
	meta, ok := Registry[pkgPath]
	return meta, ok
}
