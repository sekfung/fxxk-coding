package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"code.gitea.io/sdk/gitea"
	"github.com/alexflint/go-arg"
)

// Args 命令行参数结构
type Args struct {
	CodingServer  string `arg:"--codingserver" help:"Coding server URL" default:"https://coding.net"`
	CodingToken   string `arg:"--codingtoken,required" help:"token for Coding API access"`
	CodingProject string `arg:"--codingproject,required" help:"Coding project name, use team/project format"`
	GiteaServer   string `arg:"--giteaserver,required" help:"Gitea server URL"`
	GiteaToken    string `arg:"--giteatoken,required" help:"token for Gitea API access"`
	GiteaProject  string `arg:"--giteaproject" help:"Gitea project name, use namespace/name. defaults to Coding project name"`
}

// CodingProject Coding项目信息
type CodingProject struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	HTTPSURL    string `json:"https_url"`
	SSHURL      string `json:"ssh_url"`
	DefaultBranch string `json:"default_branch"`
}

// CodingBranch Coding分支信息
type CodingBranch struct {
	Name   string `json:"name"`
	Commit struct {
		SHA string `json:"sha"`
	} `json:"commit"`
}

// CodingTag Coding标签信息
type CodingTag struct {
	Name   string `json:"name"`
	Commit struct {
		SHA string `json:"sha"`
	} `json:"commit"`
}

// CodingClient Coding API客户端
type CodingClient struct {
	baseURL string
	token   string
	client  *http.Client
}

// NewCodingClient 创建Coding客户端
func NewCodingClient(baseURL, token string) *CodingClient {
	return &CodingClient{
		baseURL: strings.TrimSuffix(baseURL, "/"),
		token:   token,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

// makeRequest 发送HTTP请求
func (c *CodingClient) makeRequest(method, path string) (*http.Response, error) {
	url := fmt.Sprintf("%s/api%s", c.baseURL, path)
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "token "+c.token)
	req.Header.Set("Accept", "application/json")

	return c.client.Do(req)
}

// GetProject 获取项目信息
func (c *CodingClient) GetProject(teamName, projectName string) (*CodingProject, error) {
	path := fmt.Sprintf("/user/%s/project/%s/depot/%s", teamName, projectName, projectName)
	resp, err := c.makeRequest("GET", path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get project: %s, response: %s", resp.Status, string(body))
	}

	var project CodingProject
	err = json.NewDecoder(resp.Body).Decode(&project)
	return &project, err
}

// GetBranches 获取所有分支
func (c *CodingClient) GetBranches(teamName, projectName string) ([]CodingBranch, error) {
	path := fmt.Sprintf("/user/%s/project/%s/depot/%s/git/branches", teamName, projectName, projectName)
	resp, err := c.makeRequest("GET", path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get branches: %s, response: %s", resp.Status, string(body))
	}

	var branches []CodingBranch
	err = json.NewDecoder(resp.Body).Decode(&branches)
	return branches, err
}

// GetTags 获取所有标签
func (c *CodingClient) GetTags(teamName, projectName string) ([]CodingTag, error) {
	path := fmt.Sprintf("/user/%s/project/%s/depot/%s/git/tags", teamName, projectName, projectName)
	resp, err := c.makeRequest("GET", path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to get tags: %s, response: %s", resp.Status, string(body))
	}

	var tags []CodingTag
	err = json.NewDecoder(resp.Body).Decode(&tags)
	return tags, err
}

func main() {
	var args Args
	arg.MustParse(&args)

	// 解析项目名称
	codingParts := strings.Split(args.CodingProject, "/")
	if len(codingParts) != 2 {
		log.Fatal("Coding project name must be in format: team/project")
	}
	teamName, projectName := codingParts[0], codingParts[1]

	// 设置Gitea项目名称
	giteaProject := args.GiteaProject
	if giteaProject == "" {
		giteaProject = args.CodingProject
	}

	giteaParts := strings.Split(giteaProject, "/")
	if len(giteaParts) != 2 {
		log.Fatal("Gitea project name must be in format: namespace/name")
	}
	giteaOwner, giteaRepo := giteaParts[0], giteaParts[1]

	// 创建客户端
	codingClient := NewCodingClient(args.CodingServer, args.CodingToken)
	giteaClient, err := gitea.NewClient(args.GiteaServer, gitea.SetToken(args.GiteaToken))
	if err != nil {
		log.Fatalf("Failed to create Gitea client: %v", err)
	}

	// 检查Gitea项目是否已存在
	fmt.Printf("Checking if Gitea project %s exists...\n", giteaProject)
	_, resp, err := giteaClient.GetRepo(giteaOwner, giteaRepo)
	if err == nil {
		fmt.Printf("Project %s already exists in Gitea, skipping migration\n", giteaProject)
		return
	}
	if resp != nil && resp.StatusCode != 404 {
		log.Fatalf("Error checking Gitea project: %v", err)
	}

	// 获取Coding项目信息
	fmt.Printf("Getting Coding project %s...\n", args.CodingProject)
	project, err := codingClient.GetProject(teamName, projectName)
	if err != nil {
		log.Fatalf("Failed to get Coding project: %v", err)
	}

	// 创建Gitea项目
	fmt.Printf("Creating Gitea project %s...\n", giteaProject)
	createOpts := gitea.CreateRepoOption{
		Name:        giteaRepo,
		Description: project.Description,
		Private:     false, // 根据需要调整
		AutoInit:    false,
	}

	_, _, err = giteaClient.CreateRepo(createOpts)
	if err != nil {
		log.Fatalf("Failed to create Gitea repository: %v", err)
	}
	fmt.Printf("Successfully created Gitea project %s\n", giteaProject)

	// 添加远程仓库并推送所有分支和标签
	fmt.Println("Setting up git remote and pushing all branches and tags...")
	fmt.Printf("Please manually execute the following commands to complete the migration:\n\n")
	fmt.Printf("# Clone the Coding repository\n")
	fmt.Printf("git clone --mirror %s temp-repo\n", project.HTTPSURL)
	fmt.Printf("cd temp-repo\n\n")
	fmt.Printf("# Add Gitea remote\n")
	fmt.Printf("git remote add gitea %s/%s/%s.git\n", args.GiteaServer, giteaOwner, giteaRepo)
	fmt.Printf("\n# Push all branches and tags to Gitea\n")
	fmt.Printf("git push gitea --all\n")
	fmt.Printf("git push gitea --tags\n\n")
	fmt.Printf("# Clean up\n")
	fmt.Printf("cd ..\n")
	fmt.Printf("rm -rf temp-repo\n\n")

	// 获取并显示分支信息
	fmt.Println("Getting branches from Coding...")
	branches, err := codingClient.GetBranches(teamName, projectName)
	if err != nil {
		log.Printf("Warning: Failed to get branches: %v", err)
	} else {
		fmt.Printf("Found %d branches:\n", len(branches))
		for _, branch := range branches {
			fmt.Printf("  - %s (commit: %s)\n", branch.Name, branch.Commit.SHA[:8])
		}
	}

	// 获取并显示标签信息
	fmt.Println("\nGetting tags from Coding...")
	tags, err := codingClient.GetTags(teamName, projectName)
	if err != nil {
		log.Printf("Warning: Failed to get tags: %v", err)
	} else {
		fmt.Printf("Found %d tags:\n", len(tags))
		for _, tag := range tags {
			fmt.Printf("  - %s (commit: %s)\n", tag.Name, tag.Commit.SHA[:8])
		}
	}

	fmt.Println("\nMigration setup completed! Please run the git commands above to complete the migration.")
}