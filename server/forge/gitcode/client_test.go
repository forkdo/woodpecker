package gitcode

import (
	"net/url"
	"testing"
)

func TestURLEncoding(t *testing.T) {

	// 测试包含特殊字符的参数
	testCases := []struct {
		name     string
		owner    string
		repo     string
		branch   string
		expected string
	}{
		{
			name:     "normal branch",
			owner:    "user",
			repo:     "repo",
			branch:   "main",
			expected: "/repos/user/repo/branches/main",
		},
		{
			name:     "branch with slash",
			owner:    "user",
			repo:     "repo",
			branch:   "feature/test",
			expected: "/repos/user/repo/branches/feature%2Ftest",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 构建期望的端点 - 只对分支名称进行编码
			encodedBranch := url.QueryEscape(tc.branch)
			endpoint := "/repos/" + tc.owner + "/" + tc.repo + "/branches/" + encodedBranch

			if endpoint != tc.expected {
				t.Errorf("Expected endpoint %s, got %s", tc.expected, endpoint)
			}
		})
	}
}
