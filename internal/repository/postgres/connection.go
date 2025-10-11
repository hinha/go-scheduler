package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

// DBConfig holds the database configuration
type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
	DSN      string // Direct DSN string option
	Schema   string
	Debug    bool
}

// GormLogger is a custom logger adapter for GORM that uses zap
type GormLogger struct {
	ZapLogger *zap.Logger
	LogLevel  logger.LogLevel
	Debug     bool
}

// NewGormLogger creates a new GORM logger using zap
func NewGormLogger(zapLogger *zap.Logger, debug bool) *GormLogger {
	return &GormLogger{
		ZapLogger: zapLogger,
		LogLevel:  logger.Info,
		Debug:     debug,
	}
}

// LogMode sets the log level
func (l *GormLogger) LogMode(level logger.LogLevel) logger.Interface {
	newLogger := *l
	newLogger.LogLevel = level
	return &newLogger
}

// Info logs info messages
func (l GormLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if l.Debug && l.LogLevel >= logger.Info {
		l.ZapLogger.Sugar().Infof(msg, data...)
	}
}

// Warn logs warning messages
func (l GormLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if l.Debug && l.LogLevel >= logger.Warn {
		l.ZapLogger.Sugar().Warnf(msg, data...)
	}
}

// Error logs error messages
func (l GormLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if l.Debug && l.LogLevel >= logger.Error {
		l.ZapLogger.Sugar().Errorf(msg, data...)
	}
}

// Trace logs SQL queries
func (l GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	if !l.Debug || l.LogLevel <= logger.Silent {
		return
	}

	elapsed := time.Since(begin)
	sql, rows := fc()

	if err != nil && l.LogLevel >= logger.Error {
		l.ZapLogger.Error("SQL Error",
			zap.Error(err),
			zap.Duration("elapsed", elapsed),
			zap.String("sql", strings.ReplaceAll(sql, "\"", "")),
			zap.Int64("rows", rows),
		)
	} else if elapsed > 200*time.Millisecond && l.LogLevel >= logger.Warn {
		l.ZapLogger.Warn("Slow SQL Query",
			zap.Duration("elapsed", elapsed),
			zap.String("sql", strings.ReplaceAll(sql, "\"", "")),
			zap.Int64("rows", rows),
		)
	} else if l.LogLevel >= logger.Info {
		l.ZapLogger.Info("SQL Query",
			zap.Duration("elapsed", elapsed),
			zap.String("sql", strings.ReplaceAll(sql, "\"", "")),
			zap.Int64("rows", rows),
		)
	}
}

// NewDB creates a new GORM database connection
func NewDB(config *DBConfig, zapLogger *zap.Logger) (*gorm.DB, error) {
	var dsn string

	// Use DSN if provided, otherwise construct from individual parameters
	if config.DSN != "" {
		dsn = config.DSN
		// Ensure search_path includes scheduler schema
		if !strings.Contains(dsn, "search_path") {
			separator := "?"
			if strings.Contains(dsn, "?") {
				separator = "&"
			}
			dsn = dsn + separator + "search_path=scheduler,public"
		}
	} else {
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s search_path=scheduler,public",
			config.Host, config.Port, config.User, config.Password, config.DBName, config.SSLMode)
	}

	// Configure GORM with custom logger
	gormConfig := &gorm.Config{
		Logger: NewGormLogger(zapLogger, config.Debug),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		NamingStrategy: schema.NamingStrategy{TablePrefix: config.Schema + "."},
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Get underlying SQL database to configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying database: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	// Test the connection
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}
