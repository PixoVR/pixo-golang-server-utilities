package gcs

import (
	"cloud.google.com/go/storage"
	"context"
	"fmt"
	"github.com/PixoVR/pixo-golang-server-utilities/pixo-platform/blobstorage"
	"io"
	"net/http"
	neturl "net/url"
	"os"
	"strings"
)

func (c Client) UploadFile(ctx context.Context, object blobstorage.UploadableObject, fileReader io.Reader) (string, error) {
	storageClient, err := storage.NewClient(ctx)
	if err != nil {
		return "", err
	}

	bucketName := c.getBucketName(object)
	fileLocation := object.GetFileLocation()

	sanitizedFileLocation := c.SanitizeFilename(fileLocation, object.GetTimestamp())

	sw := storageClient.
		Bucket(bucketName).
		Object(sanitizedFileLocation).
		NewWriter(ctx)

	if _, err = io.Copy(sw, fileReader); err != nil {
		return "", err
	}

	if err = sw.Close(); err != nil {
		return "", err
	}

	return sanitizedFileLocation, nil
}

func (c Client) UploadRawFile(ctx context.Context, object blobstorage.UploadableObject, fileReader io.Reader) (string, error) {
	storageClient, err := storage.NewClient(ctx)
	if err != nil {
		return "", err
	}

	bucketName := c.getBucketName(object)
	fileLocation := object.GetFileLocation()

	sw := storageClient.
		Bucket(bucketName).
		Object(fileLocation).
		NewWriter(ctx)

	if _, err = io.Copy(sw, fileReader); err != nil {
		return "", err
	}

	if err = sw.Close(); err != nil {
		return "", err
	}

	return fileLocation, nil
}

func (c Client) InitResumableUpload(ctx context.Context, object blobstorage.UploadableObject, options ...blobstorage.Option) (*blobstorage.ResumableUploadResponse, error) {
	url := fmt.Sprintf("https://storage.googleapis.com/%s/%s", c.getBucketName(object), object.GetFileLocation())
	emulator := emulatorEndpoint()
	if emulator != "" {
		url = fmt.Sprintf("%s/upload/storage/v1/b/%s/o?uploadType=resumable&name=%s", emulator, c.getBucketName(object), neturl.QueryEscape(object.GetFileLocation()))
	}

	request, err := http.NewRequestWithContext(ctx, "POST", url, nil)
	if err != nil {
		return nil, err
	}

	if emulator == "" {
		accessToken, err := getAccessToken()
		if err != nil {
			return nil, err
		}
		request.Header.Add("Authorization", "Bearer "+accessToken)
	}
	request.Header.Add("Content-Length", "0")
	request.Header.Add("x-goog-resumable", "start")

	if len(options) > 0 && options[0].Origin != "" {
		request.Header.Add("Origin", options[0].Origin)
	}

	httpClient := &http.Client{}
	response, err := httpClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	expectedStatus := http.StatusCreated
	if emulator != "" {
		expectedStatus = http.StatusOK
	}
	if response.StatusCode != expectedStatus {
		bodyBytes, _ := io.ReadAll(response.Body)
		bodyString := string(bodyBytes)
		return nil, fmt.Errorf("unable to initiate multipart upload: %s", bodyString)
	}

	return &blobstorage.ResumableUploadResponse{
		UploadURL: response.Header.Get("Location"),
		Method:    http.MethodPut,
	}, nil
}

func emulatorEndpoint() string {
	host := os.Getenv("STORAGE_EMULATOR_HOST")
	if host == "" {
		return ""
	}
	if !strings.Contains(host, "://") {
		host = "http://" + host
	}
	return strings.TrimRight(host, "/")
}
