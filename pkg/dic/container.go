/*
 *  Copyright (c) 2022-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package dic

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"

	"go.osspkg.com/algorithms/graph/kahn"
	"go.osspkg.com/errors"
	"go.osspkg.com/syncing"

	"go.osspkg.com/eco/pkg/module"
	"go.osspkg.com/eco/pkg/xc"
)

const root = "ROOT"

type Container struct {
	status  syncing.Switch
	brokers []module.Broker
	bIndex  int
	storage *storage
	graph   *kahn.Graph
}

func New() *Container {
	return &Container{
		graph:   kahn.New(),
		brokers: make([]module.Broker, 0, 10),
		storage: newStorage(),
		status:  syncing.NewSwitch(),
	}
}

func (v *Container) BrokerRegister(args ...module.Broker) error {
	if v.status.IsOn() {
		return ErrDepAlreadyRunning
	}

	for _, arg := range args {
		for i := 0; i < len(v.brokers); i++ {
			if v.brokers[i].Name() == arg.Name() {
				return errors.Wrapf(ErrBrokerExist, "%s", arg.Name())
			}
		}
		v.brokers = append(v.brokers, arg)
	}

	slices.SortFunc(v.brokers, func(a, b module.Broker) int {
		return cmp.Compare(a.Priority(), b.Priority())
	})
	return nil
}

func (v *Container) Register(args ...any) error {
	if v.status.IsOn() {
		return ErrDepAlreadyRunning
	}

	for _, item := range args {
		if err := v.append(item); err != nil {
			return err
		}
	}

	return nil
}

func (v *Container) BreakPoint(arg any) error {
	if v.status.IsOn() {
		return ErrDepAlreadyRunning
	}

	obj := objectFromAny(arg)

	if obj.Type == nil || obj.Type.Kind() != reflect.Func {
		return ErrBreakPointType
	}

	v.graph.BreakPoint(obj.Address)

	return nil
}

func (v *Container) Invoke(arg any) error {
	if v.status.IsOff() {
		return ErrDepNotRunning
	}

	obj := objectFromAny(arg)

	if !obj.Value.IsValid() {
		return fmt.Errorf("got nil object value")
	}

	if obj.Type.Kind() != reflect.Func {
		return ErrInvokeType
	}

	args := make([]reflect.Value, 0, obj.Type.NumIn())
	for i := 0; i < obj.Type.NumIn(); i++ {
		inRefType := obj.Type.In(i)
		inAddress := ResolveAddress(inRefType, reflect.Value{})

		if inRefType.Kind() == reflect.Slice && isInterfaceCollection(inRefType) {
			dep := v.storage.GetCollection(inRefType)
			args = append(args, dep)
		} else {
			dep, err := v.storage.Get(inAddress)
			if err != nil {
				return err
			}
			if !dep.Value.IsValid() {
				return fmt.Errorf("dependency [%s] not initialized", inAddress)
			}
			args = append(args, dep.Value)
		}
	}

	args = obj.Value.Call(args)

	for _, arg := range args {
		if isError(arg.Type()) {
			if err, ok := arg.Interface().(error); ok && err != nil {
				return err
			}
		}
	}

	return nil
}

func (v *Container) Start(ctx xc.Context) error {
	if !v.status.On() {
		return ErrDepAlreadyRunning
	}

	v.addCollectionDependencies()

	if err := v.graph.Build(); err != nil {
		return errors.Wrapf(err, "dependency graph calculation")
	}

	if err := v.creatingObjects(); err != nil {
		return errors.Wrapf(err, "create objects")
	}

	for i := 0; i < len(v.brokers); i++ {
		h := v.brokers[i]

		v.storage.Yield(h.Apply)

		if err := h.OnStart(ctx); err != nil {
			return errors.Wrapf(err, "run handler on start")
		}

		v.bIndex = i + 1
	}

	return nil
}

func (v *Container) Stop() error {
	if !v.status.Off() {
		return nil
	}

	var errResult error
	for ; v.bIndex > 0; v.bIndex-- {
		i := v.bIndex - 1
		h := v.brokers[i]

		if err := h.OnStop(); err != nil {
			errResult = errors.Wrap(errResult, errors.Wrapf(err, "run handler on stop"))
		}
	}

	v.graph.BreakPoint("")

	return errResult
}

func (v *Container) addCollectionDependencies() {
	objects := v.storage.Items()
	for _, collection := range objects {
		if collection == nil || collection.Type == nil || !isInterfaceCollection(collection.Type) {
			continue
		}
		iface := collection.Type.Elem()
		for _, item := range objects {
			if item == nil || item.Type == nil || item.Address == collection.Address {
				continue
			}
			if item.Type.Implements(iface) {
				v.graph.Add(item.Address, collection.Address)
			}
		}
	}
}

func (v *Container) append(arg any) error {
	obj := objectFromAny(arg)

	if err := v.storage.Set(obj); err != nil {
		return err
	}

	switch obj.Type.Kind() {

	case reflect.Func:

		if obj.Type.NumIn() == 0 {
			v.graph.Add(root, obj.Address)
		}
		for i := 0; i < obj.Type.NumIn(); i++ {
			inRefType := obj.Type.In(i)
			inAddress := ResolveAddress(inRefType, reflect.Value{})
			v.graph.Add(inAddress, obj.Address)
			if err := v.storage.Set(&object{Address: inAddress, Type: inRefType}); err != nil {
				return err
			}
		}

		for i := 0; i < obj.Type.NumOut(); i++ {
			outRefType := obj.Type.Out(i)
			outAddress := ResolveAddress(outRefType, reflect.Value{})
			v.graph.Add(obj.Address, outAddress)
			if err := v.storage.Set(&object{Address: outAddress, Type: outRefType}); err != nil {
				return err
			}
		}

	case reflect.Struct:
		obj.Value = reflect.Value{}

		if obj.Type.NumField() == 0 {
			v.graph.Add(root, obj.Address)
		}
		for i := 0; i < obj.Type.NumField(); i++ {
			inRefType := obj.Type.Field(i).Type
			inAddress := ResolveAddress(inRefType, reflect.Value{})
			v.graph.Add(inAddress, obj.Address)
			if err := v.storage.Set(&object{Address: inAddress, Type: inRefType}); err != nil {
				return err
			}
		}

	default:
		v.graph.Add(root, obj.Address)
	}

	return nil
}

func (v *Container) creatingObjects() error {
	for _, objectName := range v.graph.Result() {

		switch objectName {
		case root, errorName:
			continue
		default:
		}

		obj, err := v.storage.Get(objectName)
		if err != nil {
			return errors.Wrapf(err, "object [%s] not found", objectName)
		}

		if err = v.initializeObject(obj); err != nil {
			return errors.Wrapf(err, "failed initialize object [%s]", objectName)
		}
	}

	return nil
}

func (v *Container) initializeObject(obj *object) error {
	switch obj.Type.Kind() {

	case reflect.Slice:
		if isInterfaceCollection(obj.Type) {

			dep, err := v.storage.Get(obj.Address)
			if err == nil && dep.Value.IsValid() {
				return nil
			}

			if err = v.storage.Set(&object{
				Address: obj.Address,
				Type:    obj.Type,
				Value:   v.storage.GetCollection(obj.Type),
			}); err != nil {
				return err
			}
		} else {
		}

		return nil

	case reflect.Func:

		if !obj.Value.IsValid() {
			return fmt.Errorf("got nil object value")
		}

		args := make([]reflect.Value, 0, obj.Type.NumIn())
		for i := 0; i < obj.Type.NumIn(); i++ {
			inRefType := obj.Type.In(i)
			inAddress := ResolveAddress(inRefType, reflect.Value{})

			dep, err := v.storage.Get(inAddress)
			if err != nil {
				return err
			}

			if !dep.Value.IsValid() {
				return fmt.Errorf("dependency [%s] not initialized", inAddress)
			}

			args = append(args, dep.Value)
		}

		args = obj.Value.Call(args)

		for i, arg := range args {
			returnType := obj.Type.Out(i)
			outAddress := ResolveAddress(returnType, arg)

			if isError(returnType) {
				if err, ok := arg.Interface().(error); ok && err != nil {
					return err
				}
				continue
			}

			err := v.storage.Set(&object{
				Address: outAddress,
				Type:    returnType,
				Value:   arg,
			})
			if err != nil {
				return err
			}
		}

		return nil

	case reflect.Struct:
		value := reflect.New(obj.Type)

		for i := 0; i < obj.Type.NumField(); i++ {
			inRefType := obj.Type.Field(i)
			inAddress := ResolveAddress(inRefType.Type, reflect.Value{})

			if !inRefType.IsExported() {
				continue
			}

			dep, err := v.storage.Get(inAddress)
			if err != nil {
				return err
			}
			if !dep.Value.IsValid() {
				return fmt.Errorf("dependency [%s] not initialized", inAddress)
			}

			value.Elem().FieldByName(inRefType.Name).Set(dep.Value)
		}

		obj.Value = value.Elem()

		return nil

	default:
		if !obj.Value.IsValid() {
			return fmt.Errorf("got nil object value")
		}

		return nil
	}
}
