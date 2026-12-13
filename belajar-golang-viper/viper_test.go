package belajar_golang_viper

import (
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
)

func TestViper(t *testing.T) {
	var config *viper.Viper = viper.New()

	assert.NotNil(t, config)
}

func TestViperJson(t *testing.T) {
	var config *viper.Viper = viper.New()
	config.SetConfigName("config")
	config.SetConfigType("json")
	config.AddConfigPath(".")

	//membaca file config.json
	err := config.ReadInConfig()
	assert.Nil(t, err)

	assert.Equal(t, "MyApp", config.GetString("app.name"))
	assert.Equal(t, "1.0.0", config.GetString("app.version"))
	assert.Equal(t, "Dikri Fauzan Amrulloh", config.GetString("app.author"))
	assert.Equal(t, "This is a sample application configuration file.", config.GetString("app.description"))
	assert.Equal(t, "localhost", config.GetString("database.host"))
	assert.Equal(t, 5432, config.GetInt("database.port"))
	assert.Equal(t, "dbuser", config.GetString("database.username"))
	assert.Equal(t, "dbpassword", config.GetString("database.password"))
	assert.Equal(t, "myapp_db", config.GetString("database.name"))
}

func TestViperYaml(t *testing.T) {
	var config *viper.Viper = viper.New()
	config.SetConfigFile("config.yaml")
	config.AddConfigPath(".")

	//membaca file config.json
	err := config.ReadInConfig()
	assert.Nil(t, err)

	assert.Equal(t, "MyApplication", config.GetString("app.name"))
	assert.Equal(t, "1.0.0", config.GetString("app.version"))
	assert.Equal(t, "John Doe", config.GetString("app.author"))
	assert.Equal(t, "This is a sample application configuration file.", config.GetString("app.description"))
	assert.Equal(t, "Dikri Fauzan Amrulloh", config.GetString("authors"))
	assert.Equal(t, "1.0.0", config.GetString("version"))
}

func TestViperEnv(t *testing.T) {
	var config *viper.Viper = viper.New()
	config.SetConfigFile("config.env")
	config.AddConfigPath(".")

	//membaca file config.json
	err := config.ReadInConfig()
	assert.Nil(t, err)

	assert.Equal(t, "belajar-golag-viper", config.GetString("APP_NAME"))
	assert.Equal(t, "Dikri Fauzan Amrulloh", config.GetString("APP_AUTHOR"))
	assert.Equal(t, "1.0.0", config.GetString("APP_VERSION"))
	assert.Equal(t, "localhost", config.GetString("DATABASE_HOST"))
	assert.Equal(t, 3306, config.GetInt("DATABASE_PORT"))
	assert.Equal(t, "root", config.GetString("DATABASE_USER"))
	assert.Equal(t, "secret", config.GetString("DATABASE_PASSWORD"))
}

func TestViperEnvVariable(t *testing.T) {
	var config *viper.Viper = viper.New()
	config.SetConfigFile("config.env")
	config.AddConfigPath(".")
	config.AutomaticEnv() // Membaca variabel lingkungan dari sistem operasi

	//membaca file config.json
	err := config.ReadInConfig()
	assert.Nil(t, err)

	assert.Equal(t, "belajar-golag-viper", config.GetString("APP_NAME"))
	assert.Equal(t, "Dikri Fauzan Amrulloh", config.GetString("APP_AUTHOR"))
	assert.Equal(t, "1.0.0", config.GetString("APP_VERSION"))
	assert.Equal(t, "localhost", config.GetString("DATABASE_HOST"))
	assert.Equal(t, 3306, config.GetInt("DATABASE_PORT"))
	assert.Equal(t, "root", config.GetString("DATABASE_USER"))
	assert.Equal(t, "secret", config.GetString("DATABASE_PASSWORD"))

	assert.Equal(t, "Hello", config.GetString("FROM_ENV"))
}