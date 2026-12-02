package session

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
)

// s3API is the slice of the S3 client the store uses. Tests can substitute it.
type s3API interface {
	PutObject(context.Context, *s3.PutObjectInput, ...func(*s3.Options)) (*s3.PutObjectOutput, error)
	GetObject(context.Context, *s3.GetObjectInput, ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	HeadObject(context.Context, *s3.HeadObjectInput, ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	ListObjectsV2(context.Context, *s3.ListObjectsV2Input, ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
}

type s3Store struct {
	bucket string
	api    s3API
}

var (
	s3Mu     sync.Mutex
	s3Cached *s3Store
	s3Bucket string
)

func openS3Store(bucket string) (*s3Store, error) {
	bucket = strings.TrimSpace(bucket)
	if bucket == "" || strings.ContainsAny(bucket, `/\`) {
		return nil, fmt.Errorf("saves bucket name is invalid")
	}
	s3Mu.Lock()
	defer s3Mu.Unlock()
	if s3Cached != nil && s3Bucket == bucket {
		return s3Cached, nil
	}
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		return nil, fmt.Errorf("saves bucket: %w", err)
	}
	st := &s3Store{bucket: bucket, api: s3.NewFromConfig(cfg)}
	s3Cached = st
	s3Bucket = bucket
	return st, nil
}

// saveObjectKey is users/<owner>/<file>. The owner and the file name are
// each one segment, so a value cannot reach another person's prefix.
func saveObjectKey(owner, name string) (string, error) {
	if !ValidOwner(owner) || !validBaseName(name) {
		return "", fmt.Errorf("saved model path is invalid")
	}
	return "users/" + owner + "/" + name, nil
}

func (s *s3Store) List(owner string) ([]string, error) {
	if !ValidOwner(owner) {
		return nil, fmt.Errorf("saved model path is invalid")
	}
	prefix := "users/" + owner + "/"
	var token *string
	var names []string
	for {
		out, err := s.api.ListObjectsV2(context.Background(), &s3.ListObjectsV2Input{
			Bucket:            aws.String(s.bucket),
			Prefix:            aws.String(prefix),
			Delimiter:         aws.String("/"),
			ContinuationToken: token,
		})
		if err != nil {
			return nil, err
		}
		for _, obj := range out.Contents {
			key := aws.ToString(obj.Key)
			name := strings.TrimPrefix(key, prefix)
			if name == "" || name == key || strings.Contains(name, "/") || !validBaseName(name) {
				continue
			}
			names = append(names, name)
		}
		if !aws.ToBool(out.IsTruncated) {
			return names, nil
		}
		token = out.NextContinuationToken
	}
}

func (s *s3Store) Read(owner, name string) ([]byte, error) {
	key, err := saveObjectKey(owner, name)
	if err != nil {
		return nil, err
	}
	out, err := s.api.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if s3Missing(err) {
		return nil, fmt.Errorf("unknown saved model %q", name)
	}
	if err != nil {
		return nil, err
	}
	defer out.Body.Close()
	b, err := io.ReadAll(io.LimitReader(out.Body, maxModelBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxModelBytes {
		return nil, fmt.Errorf("saved model is too large")
	}
	return b, nil
}

func (s *s3Store) Put(owner, name string, body []byte) error {
	if len(body) > maxModelBytes {
		return fmt.Errorf("saved model is too large")
	}
	key, err := saveObjectKey(owner, name)
	if err != nil {
		return err
	}
	_, err = s.api.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
		Body:   bytes.NewReader(body),
	})
	return err
}

func (s *s3Store) Has(owner, name string) (bool, error) {
	key, err := saveObjectKey(owner, name)
	if err != nil {
		return false, err
	}
	_, err = s.api.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if s3Missing(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func s3Missing(err error) bool {
	if err == nil {
		return false
	}
	var api smithy.APIError
	if errors.As(err, &api) {
		switch api.ErrorCode() {
		case "NotFound", "NoSuchKey", "404":
			return true
		}
	}
	return false
}
