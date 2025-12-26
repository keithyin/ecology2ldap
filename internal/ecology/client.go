package ecology

import (
	"context"

	"github.com/keithyin/ecology2ldap/internal/model"
)

type Client struct {
	baseURL   string
	appID     string
	appSecret string
}

func New(baseURL, appID, appSecret string) *Client {
	return &Client{
		baseURL:   baseURL,
		appID:     appID,
		appSecret: appSecret,
	}
}

// ListUsers 从 e-cology 拉取所有用户
func (c *Client) ListUsers(ctx context.Context) ([]model.User, error) {
	// TODO:
	// 1. 获取 token
	// 2. 分页拉取用户
	// 3. 映射为 model.User
	// 4. 过滤非在职

	// 示例占位
	return []model.User{
		{
			UID:        "zhangsan",
			Name:       "张三",
			Email:      "zhangsan@company.com",
			EmployeeNo: "10001",
			Active:     true,
		},
	}, nil
}
