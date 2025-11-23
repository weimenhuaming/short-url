package cmd

//
//import (
//	"MyWeb/internal/global"
//	"fmt"
//	"github.com/spf13/cobra"
//	"log"
//	"os"
//	"os/exec"
//	"strings"
//	"time"
//)
//
//const (
//	MODE_UPPER = iota + 1 // 单词转化为大写
//	MODE_LOWER            // 单词转化为小写
//)
//
//var desc = strings.Join([]string{
//	"该子命令支持单词的大小写转换，模式如下:",
//	"1: 全部单词转化为大写",
//	"2: 全部单词转化为小写",
//}, "\n")
//
//var sqlCmd = &cobra.Command{
//	Use:   "word",
//	Short: "单词格式转换",
//	Long:  desc,
//	Run: func(cmd *cobra.Command, args []string) {
//		var content string
//		switch mode {
//		case MODE_UPPER:
//			content = ToUpper(str)
//		case MODE_LOWER:
//			content = ToLower(str)
//		default:
//			log.Fatal("暂时不支持该转换模式，请执行 help word 查看帮助文档")
//		}
//		log.Printf("输出的结果：%s", content)
//	},
//}
//
//func init() {
//	wordCmd.Flags().StringVarP(&str, "str", "s", "", "请输入单词内容")
//	wordCmd.Flags().Int8VarP(&mode, "mode", "m", 0, "请输入单词转换的模式")
//}
//
//// SQL 建表函数：设置类型和存储
//func SQL() error {
//	return global.DB.Set("gorm:table_options", "ENGINE=InnoDB").AutoMigrate(
//		&database.User{},
//		&database.JwtBlacklist{},
//	)
//}
//
//func SQLExport() error {
//	mysql := global.Config.Mysql
//
//	timer := time.Now().Format("20060102")
//	sqlPath := fmt.Sprintf("mysql_%s.sql", timer)
//	cmd := exec.Command("docker", "exec", "mysql", "mysqldump", "-u"+mysql.Username, "-p"+mysql.Password, mysql.DBName)
//
//	outFile, err := os.Create(sqlPath)
//	if err != nil {
//		return err
//	}
//	defer outFile.Close()
//
//	cmd.Stdout = outFile
//	return cmd.Run()
//}
//
//func SQLImport(sqlPath string) (errs []error) {
//	byteData, err := os.ReadFile(sqlPath)
//	if err != nil {
//		return append(errs, err)
//	}
//	// 分割数据
//	sqlList := strings.Split(string(byteData), ";")
//	for _, sql := range sqlList {
//		// 去除字符串开头和结尾的空白符
//		sql = strings.TrimSpace(sql)
//		if sql == "" {
//			continue
//		}
//		// 执行sql语句
//		err = global.DB.Exec(sql).Error
//		if err != nil {
//			errs = append(errs, err)
//			continue
//		}
//	}
//	return nil
//}
