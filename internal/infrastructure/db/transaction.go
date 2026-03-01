package db

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

const (
	// TxTimeout はトランザクションのタイムアウト時間
	TxTimeout = 5 * time.Second
)

// TxManager はトランザクション管理のインターフェース
type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error
}

// txManager は TxManager インターフェースの実装
type txManager struct {
	db *gorm.DB
}

// NewTxManager は TxManager の新しいインスタンスを作成する
func NewTxManager(db *gorm.DB) TxManager {
	return &txManager{db: db}
}

// WithinTx はトランザクション内で関数を実行する
func (tm *txManager) WithinTx(ctx context.Context, fn func(ctx context.Context, tx *gorm.DB) error) error {
	// タイムアウト設定
	txCtx, cancel := context.WithTimeout(ctx, TxTimeout)
	defer cancel()

	// トランザクション開始
	tx := tm.db.WithContext(txCtx).Begin()
	if tx.Error != nil {
		return tx.Error
	}

	//
	err := fn(txCtx, tx)
	if err != nil {
		if rbErr := tx.Rollback().Error; rbErr != nil {
			return fmt.Errorf("rollback failed: %w (original error: %v)", rbErr, err)
		}
		return err
	}

	// コミット
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("commit failed: %w", err)
	}

	return nil
}
