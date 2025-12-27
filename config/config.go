package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	AzureEndpoint string `mapstructure:"AZURE_ENDPOINT"`
	AzureApiKey   string `mapstructure:"AZURE_API_KEY"`
	Dpi           int    `mapstructure:"DPI"`
	OutPutDir     string `mapstructure:"OUTPUTDIR"`
	PdfPath       string `mapstructure:"PDFPATH"`
	OpenApiKey   string `mapstructure:"OPENAI_API_KEY"`
	ApiUrl        string `mapstructure:"API_URL"`
	EmbeddingModel string `mapstructure:"EMBEDDING_MODEL"`
}

func LoadConfig(path string) (config Config, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("app")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	err = viper.ReadInConfig()
	if err != nil {
		return
	}

	err = viper.Unmarshal(&config)
	return
}
