package cmd

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var Special = "This is a special message."

var rootCmd = &cobra.Command{
	Use:	"go-cobra",
	Short: 	"Short description of the cmd line app",
	Long: 	"Long description of the cmd lind app",
}

func Excecute() {
	cobra.CheckErr(rootCmd.Execute())
}

func init() {
	rootCmd.PersistentFlags().StringP("directory", "d", "/tmp", "Path to use.")
	rootCmd.PersistentFlags().Uint("depth", 2, "Depth of search.")
	viper.BindPFlag("directory", rootCmd.PersistentFlags().Lookup("directory"))
	viper.BindPFlag("depth", rootCmd.PersistentFlags().Lookup("depth"))
}
