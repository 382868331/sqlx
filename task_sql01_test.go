package sqlx

import (
	"strings"
	"testing"
)

// 隐藏回归测试：named bulk insert 对"只有部分正则捕获"的合法/边界 SQL 不得 panic，
// 且必须返回正确的绑定结果或绑定错误。测试名唯一前缀 TestTaskSQL01。
//
// 覆盖点（对题面）：valuesReg = `\)\s*(?i)VALUES\s*\(` 只部分捕获的输入
// （有 VALUES 但缺少前导 ')' 或后随 '('，或括号不平衡等），fixBound/Named 必须
// 行为正确（原样返回/正确展开/正确错误），且任何情况下不得出现 loc[1] 越界 panic。

type taskSQL01Row struct {
	A int `db:"a"`
	B int `db:"b"`
}

func mustNoPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s: unexpected panic: %v", name, r)
		}
	}()
	f()
}

func TestTaskSQL01PartialCaptureNoPanic(t *testing.T) {
	rows := []taskSQL01Row{{1, 2}, {3, 4}}

	// 只有部分正则捕获的输入：fixBound 必须原样返回（不 panic、不展开）；
	// 经公开 API Named 也不得 panic（占位符/参数数量不一致属下游“正确错误”，
	// 由数据库驱动报告，不在本测试断言范围）。
	partial := []string{
		`INSERT INTO foo (a,b) VALUES`,          // 有 ') VALUES' 但无 '('
		`INSERT INTO foo (a,b) VALUES `,         // 尾部空白
		`INSERT INTO foo (a,b) VALUES :a, :b`,   // VALUES 后无括号
		`INSERT INTO foo VALUES (:a, :b)`,       // 无列清单：VALUES 前无 ')'
		`INSERT INTO foo (a,b) VALUES (`,        // 只有开括号
		`INSERT INTO foo (a,b) VALUES (:a`,      // 括号未闭合
		`INSERT INTO foo (a,b) VALUES (:a, YEAR(NOW())`, // 嵌套未闭合
		`INSERT INTO foo (a,b)`,                 // 无 VALUES
		`) VALUES`,                              // 裸前缀
		` VALUES (`,                             // 缺前导 ')'
		`VALUES (:a, :b)`,                       // 缺前导 ')'
		`INSERT INTO t VALUES`,                  // 无列清单且无括号
		`INSERT INTO t VALUES (:a)`,             // 无列清单但括号完整
	}
	for _, q := range partial {
		q := q
		t.Run("fixBound/"+q, func(t *testing.T) {
			var got string
			mustNoPanic(t, "fixBound", func() { got = fixBound(q, 2) })
			if got != q {
				t.Errorf("fixBound(%q,2) = %q, want unchanged %q", q, got, q)
			}
		})
		t.Run("Named/"+q, func(t *testing.T) {
			mustNoPanic(t, "Named", func() {
				Named(q, rows)
			})
		})
	}
}

func TestTaskSQL01FullCaptureCorrectExpansion(t *testing.T) {
	rows := []taskSQL01Row{{1, 2}, {3, 4}}
	cases := []struct {
		name   string
		query  string
		expect string
		args   int // 期望绑定参数数 = 命名参数数 × 2 行
	}{
		{
			name:   `normal bulk`,
			query:  `INSERT INTO foo (a,b) VALUES (:a, :b)`,
			expect: `INSERT INTO foo (a,b) VALUES (:a, :b),(:a, :b)`,
			args:   4,
		},
		{
			name:   `table name contains values`,
			query:  `INSERT INTO table_values (a, b) VALUES (:a, :b)`,
			expect: `INSERT INTO table_values (a, b) VALUES (:a, :b),(:a, :b)`,
			args:   4,
		},
		{
			name:   `on duplicate key using VALUES`,
			query:  `INSERT INTO foo (a,b) VALUES (:a, :b) ON DUPLICATE KEY UPDATE a=VALUES(a)`,
			expect: `INSERT INTO foo (a,b) VALUES (:a, :b),(:a, :b) ON DUPLICATE KEY UPDATE a=VALUES(a)`,
			args:   4,
		},
		{
			name:   `single column`,
			query:  `INSERT INTO foo (a) VALUES (:a)`,
			expect: `INSERT INTO foo (a) VALUES (:a),(:a)`,
			args:   2,
		},
		{
			name:   `function call`,
			query:  `INSERT INTO foo (a, b) VALUES (:a, YEAR(NOW()))`,
			expect: `INSERT INTO foo (a, b) VALUES (:a, YEAR(NOW())),(:a, YEAR(NOW()))`,
			args:   2,
		},
		{
			name:   `lowercase values`,
			query:  `INSERT INTO foo (a,b) values(:a, :b)`,
			expect: `INSERT INTO foo (a,b) values(:a, :b),(:a, :b)`,
			args:   4,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run("fixBound/"+tc.name, func(t *testing.T) {
			var got string
			mustNoPanic(t, "fixBound", func() { got = fixBound(tc.query, 2) })
			if got != tc.expect {
				t.Errorf("fixBound(%q,2) = %q, want %q", tc.query, got, tc.expect)
			}
		})
		t.Run("Named/"+tc.name, func(t *testing.T) {
			var out string
			var args []interface{}
			var err error
			mustNoPanic(t, "Named", func() { out, args, err = Named(tc.query, rows) })
			if err != nil {
				t.Fatalf("Named(%q) unexpected error: %v", tc.query, err)
			}
			if len(args) != tc.args {
				t.Errorf("Named(%q): got %d args, want %d", tc.query, len(args), tc.args)
			}
			if !strings.Contains(out, "),(") {
				t.Errorf("Named(%q): query %q not expanded for bulk", tc.query, out)
			}
		})
	}
}
