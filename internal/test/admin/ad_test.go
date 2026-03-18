package handeradmin

import (
	adpb "MyBlogProject/gen/api/admin/ad"
	handleradmin "MyBlogProject/internal/handler/admin"
	repoadmin "MyBlogProject/internal/repo/admin"
	srvadmin "MyBlogProject/internal/service/admin"
	"MyBlogProject/internal/test"
	"MyBlogProject/pkg/mysql"
	"context"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// 测试用的最小 Config，只关心 mysql 段
type testConfig struct {
	MySQL mysql.MySQLConfig `toml:"mysql"`
}

func newAdHandlerForTest(t *testing.T) *handleradmin.AdHandler {
	t.Helper()

	cfg := test.Load(t)

	if err := mysql.InitMySQL(&cfg.MySQL); err != nil {
		t.Fatalf("InitMySQL 失败: %v", err)
	}
	db := mysql.GetMySQL()

	adRepo := repoadmin.NewAdRepository(db)
	adService := srvadmin.NewAdService(adRepo)

	return &handleradmin.AdHandler{
		Srv:       adService,
		Validator: validator.New(),
	}
}

func TestCreateAd(t *testing.T) {
	h := newAdHandlerForTest(t)

	start, err := time.Parse(time.RFC3339, "2026-03-06T00:00:00Z")
	if err != nil {
		t.Fatalf("parse start time error: %v", err)
	}
	end, err := time.Parse(time.RFC3339, "2026-04-06T23:59:59Z")
	if err != nil {
		t.Fatalf("parse end time error: %v", err)
	}

	req := &adpb.CreateAdRequest{
		AdTitle:     "华为手机广告(单元测试版)",
		AdPicture:   "https://ts4.tc.mm.bing.net/th/id/OIP-C.99oNVL79-mntr0l5HZ0-wAHaE4?rs=1&pid=ImgDetMain&o=7&rm=3",
		AdLink:      "https://consumer.huawei.com/cn/phones/",
		AdStartTime: timestamppb.New(start),
		AdEndTime:   timestamppb.New(end),
	}

	// 调用 handler
	ctx := context.Background()
	resp, err := h.CreateAd(ctx, req)
	if err != nil {
		t.Fatalf("CreateAd returned error: %v", err)
	}
	println(resp.Msg)

}
