package interpreter

import "fmt"

type Environment struct {
	memory map[string]Object
}

func NewEnvironment() *Environment {
	return &Environment{
		memory: make(map[string]Object),
	}
}

func (e *Environment) Get(name string) (Object, error) {
	v, ok := e.memory[name]
	if !ok {
		return nil, fmt.Errorf("%s : not in memory", name)
	}
	return v, nil
}

func (e *Environment) Set(name string, value Object) {
	e.memory[name] = value
}
