package snowflake

import (
	"time"
)

var (
	sonyMachine uint16 // 机器ID
)

func getMachineID() (uint16, error) {
	return sonyMachine, nil
}

// SnowInit 雪花算法初始化函数
func SnowInit(machineId uint16) (sonyFlake *Sonyflake, err error) {
	sonyMachine = machineId
	// 初始化一个开始的时间
	t, _ := time.Parse("2006-01-02", "2025-01-12")
	// 初始化雪花的配置
	settings := Settings{
		StartTime: t,
		MachineID: getMachineID,
	}
	sonyFlake = NewSonyflake(settings) // 将生成的雪花实例赋值给全局雪花实例
	return sonyFlake, nil
}
