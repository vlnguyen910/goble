package connstr

import (
	"fmt"
	u "net/url"
	"strconv"
	"strings"
)

type ConnConfig struct {
	Driver   string
	User     string
	Password string
	Host     string
	Port     int64
	Database string
	Params   map[string]string
}

func PraseConn(raw string) (ConnConfig, error) {
	var connConfig ConnConfig
	url, err := u.Parse(raw)
	if err != nil {
		return connConfig, fmt.Errorf("error at prase raw url")
	}

	connConfig.Driver = url.Scheme
	connConfig.User = url.User.Username()
	password, hasPassword := url.User.Password()
	if !hasPassword {
		connConfig.Password = ""
	} else {
		connConfig.Password = password
	}
	connConfig.Host = url.Hostname()
	connConfig.Port, err = strconv.ParseInt(url.Port(), 10, 0)
	connConfig.Database = strings.Trim(url.Path, "/")
	fmt.Println(url.Query())
	return connConfig, nil
}
