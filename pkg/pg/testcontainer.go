// Package pg holds the Postgres plumbing shared by the app and its tests.
package pg

import "fmt"

// ContainerConfig is how to reach the test container.
type ContainerConfig struct {
	Host     string
	Port     int
	User     string
	Pass     string
	Database string
}

// DSN is a connection string for dbName on this container.
func (c *ContainerConfig) DSN(dbName string) string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		c.Host, c.Port, c.User, c.Pass, dbName)
}
