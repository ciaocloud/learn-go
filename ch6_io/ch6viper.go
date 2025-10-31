package main

import (
	"encoding/json"
	"fmt"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

type Config struct {
	MacPass		string	`mapstructure:"macos"`
	LinuxPass	string	`mapstructure:"linux"`
	WindowsPass	string	`mapstructure:"windows"`
	PostHost	string	`mapstructure:"postgres"`
	MySQLHost	string	`mapstructure:"mysql"`
	MongoHost	string	`mapstructure:"mongodb"`
}

var CONFIG_FILE = "./test_config.json"

func aliasNormalizeFunc(f *pflag.FlagSet, s string) pflag.NormalizedName {
	switch s {
	case "pass":
		s = "password"
		break
	case "ps":
		s = "password"
		break
	}
	return pflag.NormalizedName(s)
}

func PrettyPrint(v interface{}) (err error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err == nil {
		fmt.Println(string(b))
	}
	return
}

func main() {
	// Get from Command-Line Flags & Set default values
	pflag.StringP("name", "n", "Shane", "Name parameter")
	pflag.StringP("password", "p", "muahahahaha", "Password")
	pflag.CommandLine.SetNormalizeFunc(aliasNormalizeFunc)
	pflag.Parse()
	viper.BindPFlags(pflag.CommandLine)

	name := viper.GetString("name")
	password := viper.GetString("password")
	fmt.Println(name, password)

	// Get & Set ENV variables
	viper.BindEnv("PATH")
	val := viper.Get("PATH")
	fmt.Println("PATH:", val)

	viper.BindEnv("GOMAXPROCS")
	val = viper.Get("GOMAXPROCS")
	if val != nil {
		fmt.Println("GOMAXPROCS:", val)
	} else {
		fmt.Println("GOMAXPROCS not defined")
	}

	// Reading JSON Config Files
	viper.SetConfigType("json")
	viper.SetConfigFile(CONFIG_FILE)
	fmt.Printf("Using config: %s\n", viper.ConfigFileUsed())
	viper.ReadInConfig()

	if viper.IsSet("macos") {
		fmt.Println("macos:", viper.Get("macos"))
	} else {
		fmt.Println("macos not set")
	}
	if viper.IsSet("active") {
		temp := viper.Get("active")
		if temp != nil {
			postgres := viper.Get("postgres")
			mysql := viper.Get("mysql")
			mongo := viper.Get("mongodb")
			fmt.Println("Postgres:", postgres, "MySQL:", mysql, "MongoDB:", mongo)
		}
	} else {
		fmt.Println("active not set")
	}
	if !viper.IsSet("DoesNotExist") {
		fmt.Println("DoesNotExist not set")
	}
	var temp Config
	err := viper.Unmarshal(&temp)
	if err != nil {
		fmt.Println(err)
		return
	}
	PrettyPrint(temp)
}