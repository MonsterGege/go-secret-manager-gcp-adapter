package secret

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	secretmanager "cloud.google.com/go/secretmanager/apiv1"
	"cloud.google.com/go/secretmanager/apiv1/secretmanagerpb"
)

var SECRET_NAME string = "SECRET_NAME"
var PROJECT_ID string = "PROJECT_ID"

func copyToString(r io.Reader) (res string, err error) {
	var sb strings.Builder
	if _, err = io.Copy(&sb, r); err == nil {
		res = sb.String()
	}
	return
}

// get project id from api  metadata for compute
func GetComputeProjectId() (string, error) {
	project_id := os.Getenv(PROJECT_ID)
	if len(project_id) == 0 {
		client := &http.Client{}
		req, err := http.NewRequest("GET", "http://metadata/computeMetadata/v1/project/project-id", nil)
		if err != nil {
			return "", err
		}
		req.Header.Add("Metadata-Flavor", "Google")
		resp, err := client.Do(req)
		if err != nil {
			return "", err
		}
		project_id, err = copyToString(resp.Body)
		if err != nil {
			return "", err
		}
	}
	return project_id, nil
}

func LoadSecretToEnv() error {
	return LoadSecretToEnvBySecretId(os.Getenv(SECRET_NAME))
}

func LoadSecretToEnvBySecretId(secretId string) error {
	secret, err := GetSecret(secretId)
	if err != nil {
		return err
	}
	var secretMap map[string]string
	// Parse the secret payload into a map.
	err = json.Unmarshal(secret, &secretMap)
	if err != nil {
		return fmt.Errorf("json.Unmarshal: %v", err)
	}

	// Set the secret values to environment variables.
	for key, value := range secretMap {
		os.Setenv(key, value)
	}
	// Get all environment variables
	envVars := os.Environ()

	// Iterate and print each environment variable
	for _, envVar := range envVars {
		fmt.Println(envVar)
	}
	return nil
}

func GetSecret(secretId string) ([]byte, error) {
	project_id, err := GetComputeProjectId()
	if err != nil {
		return nil, err
	}
	return GetSecretByProjectIdAndSecretId(project_id, secretId)
}

// GetSecret retrieves a secret from Google Secret Manager and sets it as an environment variable.
func GetSecretByProjectIdAndSecretId(projectId string, secretID string) ([]byte, error) {
	ctx := context.Background()
	// Instantiate a Secret Manager client.
	client, err := secretmanager.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("secretmanager.NewClient: %v", err)
	}
	defer client.Close()

	// Access the secret version.
	secretRequest := &secretmanagerpb.AccessSecretVersionRequest{
		Name: fmt.Sprintf("projects/%s/secrets/%s/versions/latest", projectId, secretID),
	}
	version, err := client.AccessSecretVersion(ctx, secretRequest)
	if err != nil {
		return nil, fmt.Errorf("client.AccessSecretVersion: %v", err)
	}

	return version.Payload.Data, nil
}
