package main

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	// sugar := zap.NewExample().Sugar()
	// sugar.Infof("Hello name: %s, age: %d ", "Tri Khai", 20)

	// logger := zap.NewExample()
	// logger.Info("Hello ", zap.String("name", "Tri Khai"), zap.Int("age", 20))

	// // Developmetn và Production và Example là 3 loại logger của zap, mỗi loại có cách sử dụng khác nhau
	// logger = zap.NewExample()
	// logger.Info("Hello NewExample")

	// logger, _ = zap.NewDevelopment()
	// logger.Info("Hello NewDevelopment")

	// logger, _ = zap.NewProduction()
	// logger.Info("Hello NewProduction")

	// 3. custom
	encoder := getEncoderLog()
	sync, err := getWriterSync()
	if err != nil {
		panic(err)
	}
	core := zapcore.NewCore(encoder, sync, zapcore.InfoLevel)
	logger := zap.New(core, zap.AddCaller())
	defer logger.Sync()

	logger.Info("Info log", zap.Int("line", 1))
	logger.Error("Error log", zap.Int("line", 2))
}

// format log
func getEncoderLog() zapcore.Encoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	// 1797326000.0159833 => 2024-06-14T10:46:40.0159833Z
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	// ts -> time
	encoderConfig.TimeKey = "time"
	// from into INTO
	encoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder

	// "caller":"cli/main.log.go:22"
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder

	return zapcore.NewJSONEncoder(encoderConfig)
}

func getWriterSync() (zapcore.WriteSyncer, error) {
	err := os.MkdirAll("./log", 0755)
	if err != nil {
		return nil, err
	}

	file, err := os.OpenFile(
		"./log/log.txt",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		return nil, err
	}

	sysFile := zapcore.AddSync(file)
	sysConsole := zapcore.AddSync(os.Stderr)

	return zapcore.NewMultiWriteSyncer(sysConsole, sysFile), nil
}
