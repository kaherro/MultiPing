package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type ProbeConfig struct {
	CoordinatorURL    string
	AgentToken        string
	HeartbeatInterval time.Duration
	PollInterval      time.Duration
	Workers           int
}

func LoadProbe(path string) (ProbeConfig, error) {
	var cfg ProbeConfig
	values, err := godotenv.Read(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return cfg, errors.New("cannot read or parse probe env file")
	}
	get := func(key string) string {
		if v, ok := os.LookupEnv(key); ok {
			return v
		}
		return values[key]
	}
	u, err := url.Parse(get("COORDINATOR_URL"))
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return cfg, errors.New("invalid COORDINATOR_URL")
	}
	local := u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()
	if u.Scheme != "https" && !(local && u.Scheme == "http") {
		return cfg, errors.New("COORDINATOR_URL requires HTTPS outside localhost")
	}
	token := get("AGENT_TOKEN")
	if token == "" || strings.ContainsAny(token, " \r\n\t") {
		return cfg, errors.New("missing or invalid AGENT_TOKEN")
	}
	interval := 30 * time.Second
	if raw := get("HEARTBEAT_INTERVAL"); raw != "" {
		interval, err = time.ParseDuration(raw)
		if err != nil || interval <= 0 {
			return cfg, errors.New("invalid HEARTBEAT_INTERVAL")
		}
	}
	poll := 5 * time.Second
	if raw := get("POLL_INTERVAL"); raw != "" {
		poll, err = time.ParseDuration(raw)
		if err != nil || poll <= 0 {
			return cfg, errors.New("invalid POLL_INTERVAL")
		}
	}
	workers := 10
	if raw := get("WORKERS"); raw != "" {
		workers, err = strconv.Atoi(raw)
		if err != nil || workers <= 0 {
			return cfg, errors.New("invalid WORKERS")
		}
	}
	return ProbeConfig{
		CoordinatorURL: strings.TrimRight(u.String(), "/"), AgentToken: token,
		HeartbeatInterval: interval, PollInterval: poll, Workers: workers,
	}, nil
}
