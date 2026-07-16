package main

import (
    "log"
    "os"
    "encoding/base64"
    "gopkg.in/yaml.v3"
)

type Secret struct {
	APIVersion string            `yaml:"apiVersion"`
	Kind       string            `yaml:"kind"`
	Metadata   Metadata          `yaml:"metadata"`
	Data       map[string]string `yaml:"data"`
}
type Metadata struct {
	Name string `yaml:"name"`
}

func (c *Secret) Read(path string) *Secret {
    yamlFile, err := os.ReadFile(path)
    if err != nil {
        log.Printf("yamlFile.Get err   #%v ", err)
    }
    err = yaml.Unmarshal(yamlFile, c)
    if err != nil {
        log.Fatalf("Unmarshal: %v", err)
    }
    return c
}

func (c *Secret) Write(path string) {
  for key, _ := range c.Data {
    decoded, err := base64.StdEncoding.DecodeString(c.Data[key])
    c.Data[key] = string(decoded)
    if err != nil {
      panic(err)
    }
  }
  
  out, err := yaml.Marshal(&c)
  if err != nil {
    log.Printf("yaml write err   #%v ", err)
  }
  err = os.WriteFile(path, out, 0644)
  if err != nil {
    log.Printf("yaml write err2   #%v ", err)
  }
} 

