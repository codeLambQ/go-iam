/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"go-iam/server/internal/configs"
	"os"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"
)

var configPath *string

// serverCmd represents the server command
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "堡垒机入口",
	Long:  `堡垒机入口`,
	PreRunE: func(cmd *cobra.Command, args []string) error {
		// 判断配置文件是否存在
		if _, err := os.Stat(*configPath); err != nil {
			if os.IsNotExist(err) {
				return errors.New("文件不存在")
			} else {
				return errors.New("文件没有读取权限")
			}
		}
		fmt.Printf("configPath: %s\r\n", *configPath)
		// 读取配置文件
		bytes, err := os.ReadFile(*configPath)
		if err != nil {
			return err
		}
		// 对文件内容进行反序列化
		var cfg configs.Config
		err = yaml.Unmarshal(bytes, &cfg)
		if err != nil {
			return errors.New("配置文件反序列化失败")
		}
		fmt.Printf("port: %d\r\n", cfg.Server.Port)
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("server called")
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// serverCmd.PersistentFlags().String("foo", "", "A help for foo")
	configPath = rootCmd.PersistentFlags().StringP("config", "c", "config/settings.yaml", "程序的配置文件")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// serverCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
