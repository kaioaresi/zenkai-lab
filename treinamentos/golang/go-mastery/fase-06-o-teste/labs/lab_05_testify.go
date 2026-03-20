// =============================================================================
// Lab 05 — Testify: Assertions Profissionais
// =============================================================================
//
// Neste lab você vai aprender a usar testify/assert e testify/require para
// escrever testes mais expressivos e legíveis.
//
// Instalação:
//   go get github.com/stretchr/testify
//
// Execute: go test -v lab_05_testify.go lab_05_testify_test.go
// =============================================================================

package main

import (
	"encoding/json"
	"fmt"
	"time"
)

// =============================================================================
// Domain: Sistema de Deploy
// =============================================================================

type DeployStatus string

const (
	StatusPending  DeployStatus = "pending"
	StatusRunning  DeployStatus = "running"
	StatusSuccess  DeployStatus = "success"
	StatusFailed   DeployStatus = "failed"
	StatusRolledBack DeployStatus = "rolled_back"
)

type Deploy struct {
	ID        string       `json:"id"`
	Service   string       `json:"service"`
	Version   string       `json:"version"`
	Env       string       `json:"env"`
	Status    DeployStatus `json:"status"`
	StartedAt time.Time    `json:"started_at"`
	Duration  time.Duration `json:"duration,omitempty"`
	Tags      []string     `json:"tags,omitempty"`
}

func NewDeploy(service, version, env string) (*Deploy, error) {
	if service == "" {
		return nil, fmt.Errorf("service é obrigatório")
	}
	if version == "" {
		return nil, fmt.Errorf("version é obrigatório")
	}
	validEnvs := map[string]bool{"dev": true, "staging": true, "prod": true}
	if !validEnvs[env] {
		return nil, fmt.Errorf("env inválido: %s", env)
	}

	return &Deploy{
		ID:        fmt.Sprintf("%s-%s-%d", service, env, time.Now().UnixMilli()),
		Service:   service,
		Version:   version,
		Env:       env,
		Status:    StatusPending,
		StartedAt: time.Now(),
	}, nil
}

func (d *Deploy) ToJSON() (string, error) {
	data, err := json.Marshal(d)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
