package iostats

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCleanupCompactsDatabase(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "iostats.db")
	store, err := NewSQLiteStore(dbPath)
	if err != nil {
		t.Fatalf("创建测试数据库失败: %v", err)
	}
	defer store.Close()

	ctx := context.Background()
	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("开启事务失败: %v", err)
	}
	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO io_stats (timestamp, stat_type, live_id, platform, speed, total_bytes)
		 VALUES (?, ?, ?, ?, ?, ?)`,
	)
	if err != nil {
		t.Fatalf("准备插入语句失败: %v", err)
	}

	oldTimestamp := time.Now().AddDate(0, 0, -30).UnixMilli()
	for i := 0; i < 20000; i++ {
		if _, err := stmt.ExecContext(ctx, oldTimestamp+int64(i), StatTypeNetworkDownload, "test", "twitch", i, i*1024); err != nil {
			t.Fatalf("插入测试数据失败: %v", err)
		}
	}
	if err := stmt.Close(); err != nil {
		t.Fatalf("关闭插入语句失败: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("提交测试数据失败: %v", err)
	}

	sizeBefore := databaseDiskUsage(dbPath)
	if err := store.Cleanup(ctx, 7); err != nil {
		t.Fatalf("清理数据库失败: %v", err)
	}
	sizeAfter := databaseDiskUsage(dbPath)

	var autoVacuum int
	if err := store.db.QueryRowContext(ctx, `PRAGMA auto_vacuum`).Scan(&autoVacuum); err != nil {
		t.Fatalf("读取 auto_vacuum 失败: %v", err)
	}
	if autoVacuum != 2 {
		t.Fatalf("清理后 auto_vacuum = %d, want 2", autoVacuum)
	}
	if sizeAfter >= sizeBefore {
		t.Fatalf("数据库未收缩: before=%d, after=%d", sizeBefore, sizeAfter)
	}
}

func databaseDiskUsage(path string) int64 {
	var total int64
	for _, filePath := range []string{path, path + "-wal"} {
		info, err := os.Stat(filePath)
		if err == nil {
			total += info.Size()
		}
	}
	return total
}
