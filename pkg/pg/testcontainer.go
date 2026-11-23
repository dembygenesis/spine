// Package pg holds the Postgres plumbing shared by the app and its tests.
package pg

import (
	"context"
	"fmt"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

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

// TestContainer is a running Postgres the tests can connect to.
type TestContainer struct {
	Container testcontainers.Container
	Config    *ContainerConfig
}

func startContainer() (*TestContainer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	req := testcontainers.ContainerRequest{
		Image:        "postgres:15-alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "test",
			"POSTGRES_PASSWORD": "test",
			"POSTGRES_DB":       "testdb",
		},
		// The official image starts Postgres twice: once to run its init
		// scripts, then for real. The second "ready" line is the real one.
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(time.Minute),
	}

	c, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, fmt.Errorf("start postgres: %w", err)
	}

	host, err := c.Host(ctx)
	if err != nil {
		return nil, fmt.Errorf("container host: %w", err)
	}
	port, err := c.MappedPort(ctx, "5432")
	if err != nil {
		return nil, fmt.Errorf("container port: %w", err)
	}

	return &TestContainer{
		Container: c,
		Config: &ContainerConfig{
			Host:     host,
			Port:     port.Int(),
			User:     "test",
			Pass:     "test",
			Database: "testdb",
		},
	}, nil
}
