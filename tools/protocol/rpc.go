package main

import (
	"embed"
	"fmt"
	"text/template"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"
)

//go:embed templates/*.go.tmpl
var templateFiles embed.FS

const rpcFileName = "rpc.gen.go"

type rpcService struct {
	GoName    string
	ProtoName string
	Methods   []rpcMethod
	Remote    bool
	Aliases   []rpcMethod
	Forward   bool
}

type rpcMethod struct {
	Name         string
	ProtoName    string
	ReceiverName string
	Route        string
	Input        protogen.GoIdent
	Output       protogen.GoIdent
}

// 使用官方 Go 名称解析，兼容下划线、嵌套类型和跨包消息，不猜测生成类型名。
func generateRPC(set *descriptorpb.FileDescriptorSet, sources []string, root *descriptorpb.FileDescriptorProto, options generationOptions) ([]byte, error) {
	gen, err := (protogen.Options{}).New(&pluginpb.CodeGeneratorRequest{
		ProtoFile:      set.File,
		FileToGenerate: sources,
	})
	if err != nil {
		return nil, err
	}
	owner := gen.FilesByPath[root.GetName()]
	if owner == nil {
		return nil, fmt.Errorf("Go file for the protocol catalog not found")
	}
	var services []rpcService
	forward := options.forward
	used := map[string]bool{"RPCCaller": true}
	for _, file := range gen.Files {
		if file.GoImportPath != owner.GoImportPath {
			continue
		}
		for _, m := range file.Messages {
			if m.GoIdent.GoName == "RPCCaller" {
				return nil, fmt.Errorf("message name conflicts with RPC helper: RPCCaller")
			}
			used[m.GoIdent.GoName] = true
		}
		for _, e := range file.Enums {
			used[e.GoIdent.GoName] = true
		}
	}
	for _, file := range gen.Files {
		if !file.Generate {
			continue
		}
		for _, service := range file.Services {
			entry := rpcService{
				GoName:    service.GoName,
				ProtoName: string(service.Desc.Name()),
				Remote:    options.remote,
			}
			if forward != "" && string(service.Desc.Name()) == forward {
				for _, method := range service.Methods {
					if method.GoName != string(method.Desc.Name()) {
						return nil, fmt.Errorf("forwarding route must match the Go method name: %s.%s", forward, method.Desc.Name())
					}
					switch method.GoName {
					case "Base", "Application", "ForwardRequest", "Init", "AfterInit", "BeforeShutdown", "Shutdown":
						return nil, fmt.Errorf("forwarding method conflicts with a component field or lifecycle method: %s.%s", forward, method.GoName)
					}
				}
				for _, symbol := range []string{service.GoName + "Forwarder", "New" + service.GoName + "ForwardRequest"} {
					if used[symbol] {
						return nil, fmt.Errorf("duplicate forwarding entry point: %s", symbol)
					}
					used[symbol] = true
				}
				entry.Forward = true
				forward = ""
			}
			name := service.GoName + "RPC"
			if used[name] || used["New"+name] {
				return nil, fmt.Errorf("duplicate RPC helper name: %s", name)
			}
			used[name] = true
			used["New"+name] = true
			for _, method := range service.Methods {
				entry.Methods = append(entry.Methods, rpcMethod{
					Name:      method.GoName,
					ProtoName: string(method.Desc.Name()),
					Route:     entry.ProtoName + "." + string(method.Desc.Name()),
					Input:     method.Input.GoIdent,
					Output:    method.Output.GoIdent,
				})
			}
			if entry.Remote {
				if err := entry.prepareReceiver(used); err != nil {
					return nil, err
				}
			}
			services = append(services, entry)
		}
	}
	if forward != "" {
		return nil, fmt.Errorf("protocol service to forward not found: %s", forward)
	}
	output := gen.NewGeneratedFile(rpcFileName, owner.GoImportPath)
	functions := template.FuncMap{
		"ident": output.QualifiedGoIdent,
		"qual": func(path, name string) string {
			return output.QualifiedGoIdent(protogen.GoImportPath(path).Ident(name))
		},
	}
	layout, err := template.New("rpc.go.tmpl").Funcs(functions).ParseFS(
		templateFiles, "templates/rpc.go.tmpl", "templates/remote.go.tmpl", "templates/forwarder.go.tmpl",
	)
	if err != nil {
		return nil, err
	}
	data := struct {
		Header   string
		Package  protogen.GoPackageName
		Services []rpcService
	}{
		Header:   generatedGoHeader,
		Package:  owner.GoPackageName,
		Services: services,
	}
	if err = layout.Execute(output, data); err != nil {
		return nil, err
	}
	return output.Content()
}

func (service *rpcService) prepareReceiver(packageNames map[string]bool) error {
	for _, name := range []string{service.GoName + "Remote", "Register" + service.GoName + "Remote"} {
		if packageNames[name] {
			return fmt.Errorf("duplicate RPC receiver name: %s", name)
		}
		packageNames[name] = true
	}
	methodNames := make(map[string]bool, len(service.Methods))
	for _, method := range service.Methods {
		if methodNames[method.Name] {
			return fmt.Errorf("duplicate Go method name in RPC service %s: %s", service.ProtoName, method.Name)
		}
		methodNames[method.Name] = true
	}
	for index := range service.Methods {
		method := &service.Methods[index]
		method.ReceiverName = method.Name
		// 组件生命周期占用这四个 Go 方法名，协议路由仍保留原名。
		switch method.Name {
		case "Init", "AfterInit", "BeforeShutdown", "Shutdown":
			for methodNames[method.ReceiverName] {
				method.ReceiverName += "RPC"
			}
			methodNames[method.ReceiverName] = true
		}
		if method.ReceiverName != method.ProtoName {
			service.Aliases = append(service.Aliases, *method)
		}
	}
	return nil
}
