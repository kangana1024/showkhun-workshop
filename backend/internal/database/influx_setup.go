package database

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/config"

	ihttp "github.com/influxdata/influxdb-client-go/v2/api/http"
	"github.com/influxdata/influxdb-client-go/v2/domain"
)

// BucketSpec describes a bucket the platform expects to exist with a given
// retention period.
type BucketSpec struct {
	Name      string
	Retention time.Duration
}

// EnsureBuckets creates the platform's storage buckets if they are missing and
// aligns the retention of any that already exist. It is idempotent and safe to
// call on every startup.
//
// It requires a token with bucket-management privileges. When the configured
// token is read-only (or bucket management is otherwise unavailable) callers can
// disable this routine via APP_INFLUX_ENSURE_BUCKETS=false and provision buckets
// out of band (e.g. the docker-compose init).
func (i *Influx) EnsureBuckets(ctx context.Context, cfg config.InfluxConfig) error {
	specs := []BucketSpec{
		{Name: cfg.Bucket, Retention: cfg.RawRetention},
	}
	if cfg.DownsampleBucket != "" && cfg.DownsampleBucket != cfg.Bucket {
		specs = append(specs, BucketSpec{Name: cfg.DownsampleBucket, Retention: cfg.DownsampleRetention})
	}

	orgAPI := i.client.OrganizationsAPI()
	org, err := orgAPI.FindOrganizationByName(ctx, i.org)
	if err != nil {
		return fmt.Errorf("ensure buckets: find org %q: %w", i.org, err)
	}

	for _, spec := range specs {
		if err := i.ensureBucket(ctx, org, spec); err != nil {
			return err
		}
	}
	return nil
}

// ensureBucket creates a single bucket or aligns its retention if present.
func (i *Influx) ensureBucket(ctx context.Context, org *domain.Organization, spec BucketSpec) error {
	bucketsAPI := i.client.BucketsAPI()

	existing, err := bucketsAPI.FindBucketByName(ctx, spec.Name)
	if err == nil && existing != nil {
		// Bucket exists; align retention if it drifted.
		want := int64(spec.Retention / time.Second)
		if len(existing.RetentionRules) == 0 || existing.RetentionRules[0].EverySeconds != want {
			existing.RetentionRules = domain.RetentionRules{
				{EverySeconds: want, Type: retentionExpire()},
			}
			if _, err := bucketsAPI.UpdateBucket(ctx, existing); err != nil {
				return fmt.Errorf("ensure buckets: update retention for %q: %w", spec.Name, err)
			}
		}
		return nil
	}
	// Treat any lookup error as "not found" and attempt creation; a real
	// permission/connectivity error surfaces from the create call below.
	if err != nil && !isNotFound(err) {
		// Non-not-found errors still let us try create; if create also fails the
		// underlying cause is reported.
		_ = err
	}

	rule := domain.RetentionRule{EverySeconds: int64(spec.Retention / time.Second), Type: retentionExpire()}
	if _, err := bucketsAPI.CreateBucketWithName(ctx, org, spec.Name, rule); err != nil {
		return fmt.Errorf("ensure buckets: create %q: %w", spec.Name, err)
	}
	return nil
}

// retentionExpire returns a pointer to the "expire" retention rule type.
func retentionExpire() *domain.RetentionRuleType {
	t := domain.RetentionRuleTypeExpire
	return &t
}

// isNotFound reports whether err looks like a "bucket not found" lookup error.
func isNotFound(err error) bool {
	if err == nil {
		return false
	}
	var apiErr *ihttp.Error
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusNotFound || apiErr.Code == string(domain.ErrorCodeNotFound)
	}
	return false
}
