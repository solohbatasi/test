package storage

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

type S3 struct {
	endpoint, bucket, region, accessKey, secretKey string
	client                                         *http.Client
}

func NewS3(endpoint, bucket, region, accessKey, secretKey string) *S3 {
	return &S3{endpoint: strings.TrimRight(endpoint, "/"), bucket: bucket, region: region, accessKey: accessKey, secretKey: secretKey, client: &http.Client{Timeout: 60 * time.Second}}
}
func (s *S3) Put(ctx context.Context, key string, r io.Reader) error {
	body, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	resp, err := s.do(ctx, http.MethodPut, key, body)
	if err == nil {
		defer resp.Body.Close()
	}
	return validStatus(resp, err)
}
func (s *S3) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	resp, err := s.do(ctx, http.MethodGet, key, nil)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		resp.Body.Close()
		return nil, fmt.Errorf("object storage returned %d", resp.StatusCode)
	}
	return resp.Body, nil
}
func (s *S3) Delete(ctx context.Context, key string) error {
	resp, err := s.do(ctx, http.MethodDelete, key, nil)
	if err == nil {
		defer resp.Body.Close()
	}
	return validStatus(resp, err)
}
func validStatus(resp *http.Response, err error) error {
	if err != nil {
		return err
	}
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("object storage returned %d", resp.StatusCode)
	}
	return nil
}
func (s *S3) do(ctx context.Context, method, key string, body []byte) (*http.Response, error) {
	u, err := url.Parse(s.endpoint)
	if err != nil {
		return nil, err
	}
	u.Path = path.Join(u.Path, s.bucket, key)
	payload := sha256.Sum256(body)
	payloadHex := hex.EncodeToString(payload[:])
	now := time.Now().UTC()
	date := now.Format("20060102")
	amz := now.Format("20060102T150405Z")
	canonicalURI := strings.ReplaceAll(u.EscapedPath(), "%2F", "/")
	headers := fmt.Sprintf("host:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n", u.Host, payloadHex, amz)
	canonical := method + "\n" + canonicalURI + "\n\n" + headers + "\nhost;x-amz-content-sha256;x-amz-date\n" + payloadHex
	canonicalHash := sha256.Sum256([]byte(canonical))
	scope := date + "/" + s.region + "/s3/aws4_request"
	toSign := "AWS4-HMAC-SHA256\n" + amz + "\n" + scope + "\n" + hex.EncodeToString(canonicalHash[:])
	kDate := hmacSHA([]byte("AWS4"+s.secretKey), date)
	kRegion := hmacSHA(kDate, s.region)
	kService := hmacSHA(kRegion, "s3")
	kSigning := hmacSHA(kService, "aws4_request")
	signature := hex.EncodeToString(hmacSHA(kSigning, toSign))
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-amz-date", amz)
	req.Header.Set("x-amz-content-sha256", payloadHex)
	req.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature=%s", s.accessKey, scope, signature))
	return s.client.Do(req)
}
func hmacSHA(key []byte, value string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(value))
	return mac.Sum(nil)
}
