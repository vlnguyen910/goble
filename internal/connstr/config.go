package connstr

type ConnConfig struct {
	Driver   Driver
	User     string
	Password string
	Host     string
	Port     int
	Database string
	Params   map[string]string
}
