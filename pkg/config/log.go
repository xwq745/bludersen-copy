package config

type Log struct {
	Level   string `json:"level"`
	NoColor bool   `json:"noColor"`
	Format  string `json:"format"`

	FilePath   string `json:"filePath"`
	MaxSize    int    `json:"maxSize"`
	MaxAge     int    `json:"maxAge"`
	MaxBackups int    `json:"maxBackups"`
	Compress   bool   `json:"compress"`
}
