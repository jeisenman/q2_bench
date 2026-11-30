package connections_test

import (
	"bytes"
	"context"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

const productionSubscription = "71aa0ec0-8411-43a2-9908-ddd2add764eb"

type kubeconfig struct {
	Current  string `yaml:"current-context"`
	Contexts []struct {
		Name    string `yaml:"name"`
		Context struct {
			Cluster string `yaml:"cluster"`
			User    string `yaml:"user"`
		} `yaml:"context"`
	} `yaml:"contexts"`
	Clusters []struct {
		Name    string `yaml:"name"`
		Cluster struct {
			Server string `yaml:"server"`
		} `yaml:"cluster"`
	} `yaml:"clusters"`
	Users []struct {
		Name string `yaml:"name"`
		User struct {
			Exec struct {
				Command string   `yaml:"command"`
				Args    []string `yaml:"args"`
			} `yaml:"exec"`
		} `yaml:"user"`
	} `yaml:"users"`
}

func TestUSDefaultToCanadaConnection(t *testing.T) {
	if os.Getenv("Q2_LIVE_US_CA") != "1" {
		t.Skip("Live Azure and Kubernetes connection test requires Q2_LIVE_US_CA=1")
	}
	for _, executable := range []string{"az", "kubectl", "kubelogin"} {
		if _, err := exec.LookPath(executable); err != nil {
			t.Fatalf("Required CLI is unavailable: %s", executable)
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal("Cannot resolve the normal kubeconfig directory")
	}
	normal := filepath.Join(home, ".kube", "config")
	before, err := os.ReadFile(normal)
	if err != nil {
		t.Fatal("Cannot read normal kubeconfig")
	}
	info, err := os.Stat(normal)
	if err != nil {
		t.Fatal("Cannot inspect normal kubeconfig permissions")
	}
	initial := decodeConfig(t, before)
	if initial.Current != "l3-us01" {
		t.Fatal("Test requires the normal kubeconfig to select l3-us01; it will not change that selection")
	}
	t.Cleanup(func() {
		after, readErr := os.ReadFile(normal)
		afterInfo, statErr := os.Stat(normal)
		if readErr != nil || !bytes.Equal(before, after) {
			t.Error("Normal kubeconfig contents changed during the test; no automatic restoration was attempted")
		} else {
			t.Log("PASS: normal kubeconfig contents and default US context unchanged")
		}
		if statErr != nil || afterInfo.Mode().Perm() != info.Mode().Perm() {
			t.Error("Normal kubeconfig permissions changed during the test")
		}
	})
	file := filepath.Join(t.TempDir(), "config")
	env := isolatedEnvironment(os.Environ(), file)
	run := func(stage, executable string, args ...string) []byte {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, executable, args...)
		cmd.Env = env
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); err != nil {
			category := "CLI request failed"
			message := strings.ToLower(stderr.String())
			switch {
			case ctx.Err() != nil:
				category = "deadline exceeded"
			case strings.Contains(message, "forbidden"), strings.Contains(message, "403"):
				category = "authorization denied"
			case strings.Contains(message, "az login"), strings.Contains(message, "aadsts"):
				category = "Azure sign-in required"
			case strings.Contains(message, "timeout"), strings.Contains(message, "deadline"):
				category = "connection timed out"
			}
			t.Fatalf("%s: %s; raw CLI output withheld", stage, category)
		}
		return stdout.Bytes()
	}
	exported := run("Export US context", "kubectl", "--kubeconfig", normal,
		"config", "view", "--raw", "--flatten", "--minify", "--context", "l3-us01", "-o", "json")
	seed := decodeConfig(t, exported)
	if seed.Current != "l3-us01" || len(seed.Contexts) != 1 || seed.Contexts[0].Name != "l3-us01" {
		t.Fatal("Starting configuration must select US and exclude Canada")
	}
	if err := os.WriteFile(file, exported, 0600); err != nil {
		t.Fatal("Cannot write isolated kubeconfig")
	}
	t.Log("PASS: isolated starting configuration selects US and has no Canada context")
	run("Azure authentication", "az", "account", "get-access-token", "--subscription",
		productionSubscription, "--resource", "https://management.azure.com/", "--query", "expiresOn", "-o", "tsv")
	run("Fetch Canada credentials", "az", "aks", "get-credentials", "--subscription", productionSubscription,
		"--resource-group", "PL-GROUP-CA-L3AKS-PROD-02", "--name", "pl-aks-ca-l3aks-prod-02",
		"--context", "l3-ca02", "--file", file, "--format", "exec", "--overwrite-existing", "--only-show-errors")
	run("Select Azure CLI authentication", "kubelogin", "convert-kubeconfig", "--kubeconfig", file,
		"--context", "l3-ca02", "--login", "azurecli")
	configured, err := os.ReadFile(file)
	if err != nil {
		t.Fatal("Cannot read isolated credentials")
	}
	ca := decodeConfig(t, configured)
	if ca.Current != "l3-ca02" {
		t.Fatal("Canada was not selected in the isolated configuration")
	}
	var clusterName, userName, server string
	for _, c := range ca.Contexts {
		if c.Name == "l3-ca02" {
			clusterName, userName = c.Context.Cluster, c.Context.User
		}
	}
	for _, c := range ca.Clusters {
		if c.Name == clusterName {
			server = c.Cluster.Server
		}
	}
	cliAuth := false
	for _, user := range ca.Users {
		if user.Name != userName || filepath.Base(user.User.Exec.Command) != "kubelogin" {
			continue
		}
		args := user.User.Exec.Args
		for i := 0; i+1 < len(args); i++ {
			if (args[i] == "--login" || args[i] == "-l") && args[i+1] == "azurecli" {
				cliAuth = true
			}
		}
	}
	if !cliAuth {
		t.Fatal("Canada must use the existing Azure CLI session, not device-code authentication")
	}
	fqdn := strings.TrimSpace(string(run("Verify Canada endpoint", "az", "aks", "show", "--subscription",
		productionSubscription, "--resource-group", "PL-GROUP-CA-L3AKS-PROD-02", "--name",
		"pl-aks-ca-l3aks-prod-02", "--query", "fqdn", "-o", "tsv", "--only-show-errors")))
	endpoint, err := url.Parse(server)
	if err != nil || endpoint.Scheme != "https" || fqdn == "" || endpoint.Hostname() != fqdn {
		t.Fatal("Canada context does not match the Azure-reported Canada API endpoint")
	}
	t.Log("PASS: Canada credentials use Azure CLI authentication and the verified Canada endpoint")
	namespace := run("Read Canada Kubernetes", "kubectl", "--kubeconfig", file, "--context", "l3-ca02",
		"--request-timeout=15s", "get", "namespace", "scheduler", "-o", "jsonpath={.metadata.name}")
	if string(namespace) != "scheduler" {
		t.Fatal("Canada namespace response did not match the requested resource")
	}
	t.Log("PASS: authenticated Canada scheduler namespace read")
	run("Read Canada storage", "az", "storage", "container", "list", "--account-name", "pladls2cacdatamartprod",
		"--auth-mode", "login", "--num-results", "1", "--query", "length(@)", "-o", "json", "--only-show-errors")
	t.Log("PASS: authenticated Canada data lake container-list read; no US data queries or production writes issued")
}

func decodeConfig(t *testing.T, raw []byte) kubeconfig {
	t.Helper()
	var result kubeconfig
	if err := yaml.Unmarshal(raw, &result); err != nil {
		t.Fatal("Cannot decode kubeconfig; credential contents withheld")
	}
	return result
}

func isolatedEnvironment(environ []string, file string) []string {
	result := make([]string, 0, len(environ)+1)
	for _, entry := range environ {
		if !strings.HasPrefix(entry, "KUBECONFIG=") {
			result = append(result, entry)
		}
	}
	return append(result, "KUBECONFIG="+file)
}
