package config

import (
	"github.com/spf13/viper"
)

const (
	GODADDY_API_KEY    = "godaddy.api.key"
	GODADDY_API_SECRET = "godaddy.api.secret"
	GODADDY_BASE_URL   = "godaddy.base.url"

	DEEPSEEK_API_KEY    = "deepseek.api.key"
	DEEPSEEK_BASE_URL   = "deepseek.api.url"
	DEEPSEEK_MODEL_NAME = "deepseek.model.name"

	// LLM provider (any OpenAI-compatible endpoint; defaults to Google Gemini)
	LLM_API_KEY    = "llm.api.key"
	LLM_BASE_URL   = "llm.base.url"
	LLM_MODEL_NAME = "llm.model.name"
)

func Init() {
	_ = viper.BindEnv(GODADDY_API_KEY, "GODADDY_API_KEY")
	_ = viper.BindEnv(GODADDY_API_SECRET, "GODADDY_API_SECRET")
	_ = viper.BindEnv(GODADDY_BASE_URL, "GODADDY_BASE_URL")

	_ = viper.BindEnv(DEEPSEEK_API_KEY, "DEEPSEEK_API_KEY")
	_ = viper.BindEnv(DEEPSEEK_BASE_URL, "DEEPSEEK_BASE_URL")
	_ = viper.BindEnv(DEEPSEEK_MODEL_NAME, "DEEPSEEK_MODEL_NAME")

	_ = viper.BindEnv(LLM_API_KEY, "LLM_API_KEY")
	_ = viper.BindEnv(LLM_BASE_URL, "LLM_BASE_URL")
	_ = viper.BindEnv(LLM_MODEL_NAME, "LLM_MODEL_NAME")

	viper.SetDefault(DEEPSEEK_MODEL_NAME, "deepseek-chat")
	viper.SetDefault(DEEPSEEK_BASE_URL, "https://api.deepseek.com/v1/chat/completions")

	viper.SetDefault(LLM_BASE_URL, "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions")
	viper.SetDefault(LLM_MODEL_NAME, "gemini-2.5-flash")
	viper.SetDefault(GODADDY_BASE_URL, "https://api.ote-godaddy.com")

}
