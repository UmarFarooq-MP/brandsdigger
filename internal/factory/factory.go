package factory

import (
	"brandsdigger/internal/config"
	"brandsdigger/internal/domain/auth"
	"brandsdigger/internal/domain/dns"
	"brandsdigger/internal/domain/names"
	"brandsdigger/internal/infrastructure/client/openai"
	"brandsdigger/internal/infrastructure/client/rdap"
	lJwt "brandsdigger/internal/infrastructure/jwt"

	"github.com/spf13/viper"
)

// Generate Global variable, but uninitialized initially
var (
	Generate        names.Generator
	DomainValidator dns.DomainValidator
	Token           auth.TokenService
)

// Init function to initialize Generate
func Init() {

	config.Init()
	Generate = openai.New(
		viper.GetString(config.LLM_API_KEY),
		viper.GetString(config.LLM_BASE_URL),
		viper.GetString(config.LLM_MODEL_NAME),
	)
	// Free domain check via the Verisign RDAP registry (.com); no API key needed
	DomainValidator = rdap.New("https://rdap.verisign.com/com/v1")
	Token = lJwt.New("Shahroz_is_gay")
}
