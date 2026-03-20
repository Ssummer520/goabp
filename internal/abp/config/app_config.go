package config

type AppConfig struct {
	App            AppSettings          `json:"app"`
	Database       DatabaseConfig       `json:"database"`
	Redis          RedisConfig          `json:"redis"`
	Cache          CacheConfig          `json:"cache"`
	Localization   LocalizationConfig   `json:"localization"`
	MultiTenancy   MultiTenancyConfig   `json:"multiTenancy"`
	Auth           AuthConfig           `json:"auth"`
	Swagger        SwaggerConfig        `json:"swagger"`
	BackgroundJobs BackgroundJobsConfig `json:"backgroundJobs"`
	Audit          AuditConfig          `json:"audit"`
}

type AppSettings struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Environment string `json:"environment"`
	Host        string `json:"host"`
	Port        int    `json:"port"`
}

type DatabaseConfig struct {
	Provider      string `json:"provider"` // "postgres" | "mysql" | "sqlite"
	ConnectionStr string `json:"connectionStr"`
	MaxOpenConns  int    `json:"maxOpenConns"`
	MaxIdleConns  int    `json:"maxIdleConns"`
	ConnMaxLife   int    `json:"connMaxLifeMinutes"`
}

type RedisConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}

type CacheConfig struct {
	Provider string            `json:"provider"` // "memory" | "redis"
	Settings CacheItemSettings `json:"settings"`
}

type CacheItemSettings struct {
	DefaultExpireMinutes int `json:"defaultExpireMinutes"`
}

type LocalizationConfig struct {
	DefaultLanguage string   `json:"defaultLanguage"`
	SupportedLangs  []string `json:"supportedLangs"`
	Sources         []string `json:"sources"`
}

type MultiTenancyConfig struct {
	IsEnabled bool `json:"isEnabled"`
}

type AuthConfig struct {
	Enabled bool      `json:"enabled"`
	JWT     JWTConfig `json:"jwt"`
}

type JWTConfig struct {
	Secret     string `json:"secret"`
	Issuer     string `json:"issuer"`
	Audience   string `json:"audience"`
	ExpireMins int    `json:"expireMins"`
}

type SwaggerConfig struct {
	Enabled bool   `json:"enabled"`
	URL     string `json:"url"`
	Title   string `json:"title"`
}

type BackgroundJobsConfig struct {
	IsEnabled        bool `json:"isEnabled"`
	WorkerCount      int  `json:"workerCount"`
	QueuedJobsMaxLen int  `json:"queuedJobsMaxLen"`
}

type AuditConfig struct {
	IsEnabled         bool `json:"isEnabled"`
	LogAllOperations  bool `json:"logAllOperations"`
	LogErrors         bool `json:"logErrors"`
	LogMethodParams   bool `json:"logMethodParams"`
	LogReturnValues   bool `json:"logReturnValues"`
	MaxDurationMillis int  `json:"maxDurationMillis"`
}

func DefaultAppConfig() *AppConfig {
	return &AppConfig{
		App: AppSettings{
			Name:        "GoABP Application",
			Version:     "1.0.0",
			Environment: "Development",
			Port:        5000,
		},
		Database: DatabaseConfig{
			Provider:      "sqlite",
			ConnectionStr: "data.db",
			MaxOpenConns:  100,
			MaxIdleConns:  10,
			ConnMaxLife:   30,
		},
		Cache: CacheConfig{
			Provider: "memory",
			Settings: CacheItemSettings{
				DefaultExpireMinutes: 60,
			},
		},
		Localization: LocalizationConfig{
			DefaultLanguage: "zh-CN",
			SupportedLangs:  []string{"zh-CN", "en-US"},
			Sources:         []string{"localization"},
		},
		MultiTenancy: MultiTenancyConfig{
			IsEnabled: false,
		},
		Auth: AuthConfig{
			Enabled: false,
		},
		Swagger: SwaggerConfig{
			Enabled: false,
			URL:     "/swagger/doc.json",
			Title:   "GoABP API",
		},
		BackgroundJobs: BackgroundJobsConfig{
			IsEnabled:   false,
			WorkerCount: 4,
		},
		Audit: AuditConfig{
			IsEnabled:        true,
			LogAllOperations: false,
			LogErrors:        true,
		},
	}
}
