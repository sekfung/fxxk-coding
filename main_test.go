package main

import (
	"strings"
	"testing"
)

// TestNewCodingClient 测试Coding客户端创建
func TestNewCodingClient(t *testing.T) {
	client := NewCodingClient("https://coding.net", "test-token")
	if client == nil {
		t.Error("Expected client to be created, got nil")
	}
	if client.baseURL != "https://coding.net" {
		t.Errorf("Expected baseURL to be 'https://coding.net', got '%s'", client.baseURL)
	}
	if client.token != "test-token" {
		t.Errorf("Expected token to be 'test-token', got '%s'", client.token)
	}
}

// TestNewCodingClientWithTrailingSlash 测试带尾部斜杠的URL处理
func TestNewCodingClientWithTrailingSlash(t *testing.T) {
	client := NewCodingClient("https://coding.net/", "test-token")
	if client.baseURL != "https://coding.net" {
		t.Errorf("Expected baseURL to be 'https://coding.net', got '%s'", client.baseURL)
	}
}

// TestArgsValidation 测试参数验证逻辑
func TestArgsValidation(t *testing.T) {
	tests := []struct {
		name    string
		project string
		valid   bool
	}{
		{"valid project", "team/project", true},
		{"invalid project - no slash", "teamproject", false},
		{"invalid project - multiple slashes", "team/sub/project", false},
		{"invalid project - empty", "", false},
		{"invalid project - only slash", "/", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parts := strings.Split(tt.project, "/")
			isValid := len(parts) == 2 && parts[0] != "" && parts[1] != ""
			if isValid != tt.valid {
				t.Errorf("Expected validation result %v for project '%s', got %v", tt.valid, tt.project, isValid)
			}
		})
	}
}