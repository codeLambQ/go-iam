/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"errors"
	"fmt"
	"go-iam/server/internal/configs"
	"go-iam/server/internal/static"
	"os"
	"sync"

	"github.com/spf13/cobra"
)

var configPath *string
var wg sync.WaitGroup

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
		// 将配置文件地址设置到环境变量
		if err := os.Setenv(static.CfgPath, *configPath); err != nil {
			return errors.New("添加配置文件路径到环境变量失败")
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		for i := 0; i < 3; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				fmt.Printf("port: %d\r\n", configs.GetConfig().Server.Port)
			}()
		}
		wg.Wait()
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
