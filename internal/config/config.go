package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)


type Config struct{
    DbURL string `json:"db_url"`
    CurrentUserName string `json:"current_user_name"`
}

const configFileName = ".gatorconfig.json"

func getConfigFilePath() (string, error){
    home, err := os.UserHomeDir()
    if err != nil{
        return "", fmt.Errorf("Unable to get home dir: %w", err)
    }
    return home + "/" + configFileName, nil
}
func Read() (Config, error){
    configPath, err := getConfigFilePath()
    if err != nil{
        return Config{}, err
    }
    file, err := os.OpenFile(configPath,os.O_RDONLY, 0644)
    if err != nil{
        return Config{}, fmt.Errorf("os opening file: %w", err)
    }
    defer file.Close()
    data, err := io.ReadAll(file)
    if err !=nil{
        return Config{}, fmt.Errorf("os reading file: %w", err)
    }
    fmt.Println("number of bytes in the file", len(data))
    var cfg Config
    if err := json.Unmarshal(data, &cfg); err != nil {
        return Config{}, fmt.Errorf("converting bytes to json: %w", err)
    }
    return cfg, nil
}

func write(cfg Config) error{
    configFilePath, err := getConfigFilePath()
    if err != nil{
        return err
    }
    data, err := json.Marshal(cfg)
    if err != nil{
        return err
    }
    // file,err := os.OpenFile(configFilePath, os.O_WRONLY, 0644)
    // if err != nil{
    //     return err
    // }
    // defer file.Close()
    // n, err := file.Write(data)
    // if err != nil{
    //     return err
    // }
    // fmt.Println("number of bytes written into the file:", n)
    err = os.WriteFile(configFilePath, data, 0644)
    if err != nil{
        fmt.Printf("Error while writting file: %v",err)
        return err
    }
    return nil
}

func (cfg *Config) SetUser(username string) error{
    cfg.CurrentUserName = username
    if cfg.CurrentUserName == ""{
        return fmt.Errorf("provide a valid user")
    }
    if cfg.DbURL == ""{
        return fmt.Errorf("db url not provided")
    }
    err := write(*cfg)
    if err != nil{
        return fmt.Errorf("error writing file: %w", err)
    }
    return nil
}