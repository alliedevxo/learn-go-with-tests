package main

import "fmt"

const englishHelloPrefix = "Hello, "
const spanishHelloPrefix = "Hola, "
const frenchHelloPrefix = "Bonjour, "

func localizeGreeting(language string) string {
	supportedLanguages := map[string]string{
		"English": englishHelloPrefix,
		"Spanish": spanishHelloPrefix,
		"French": frenchHelloPrefix,
	}

	greeting := supportedLanguages[language]

	if greeting != "" {
		return greeting
	}

	return englishHelloPrefix
}

func Hello(name string, language string) string {
	if name == "" {
		name = "world"
	}

	return localizeGreeting(language) + name
}

func main() {
	fmt.Println(Hello("Allie", ""))
}
