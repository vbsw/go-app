/*
 *          Copyright 2026, Vitali Baumtrok.
 * Distributed under the Boost Software License, Version 1.0.
 *     (See accompanying file LICENSE or copy at
 *        http://www.boost.org/LICENSE_1_0.txt)
 */

package appmod

// #include "testhelper.h"
import "C"
import (
	"unsafe"
)

type tTestModule0Params struct {
	a int
}

type tTestModuleAParams struct {
	a int
}

type tTestModuleBParams struct {
	a int
}

type tTestModuleCParams struct {
	a int
}

type tTestModule0 struct {
	Params tTestModule0Params
}

type tTestModuleA struct {
	Params tTestModuleAParams
}

type tTestModuleB struct {
	Params tTestModuleBParams
}

type tTestModuleC struct {
	Params tTestModuleCParams
}

func name0() unsafe.Pointer {
	return unsafe.Pointer(C.module_0_name)
}

func (mod *tTestModule0) AsError(num1, num2 uint, str string) error {
	return nil
}

func (mod *tTestModule0) CBatch(task Task) (unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) {
	if task == Init {
		return unsafe.Pointer(C.module_0_init), nil, unsafe.Pointer(C.module_0_name)
	}
	return nil, nil, nil
}

func (mod *tTestModule0) SetCData(task Task, data unsafe.Pointer) {
}

func (mod *tTestModuleA) AsError(num1, num2 uint, str string) error {
	return nil
}

func (mod *tTestModuleA) CBatch(task Task) (unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) {
	if task == Init {
		return unsafe.Pointer(C.module_a_init), nil, unsafe.Pointer(C.module_a_name)
	}
	return nil, nil, nil
}

func (mod *tTestModuleA) SetCData(task Task, data unsafe.Pointer) {
}

func (mod *tTestModuleB) AsError(num1, num2 uint, str string) error {
	return nil
}

func (mod *tTestModuleB) CBatch(task Task) (unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) {
	if task == Init {
		return unsafe.Pointer(C.module_b_init), nil, unsafe.Pointer(C.module_b_name)
	}
	return nil, nil, nil
}

func (mod *tTestModuleB) SetCData(task Task, data unsafe.Pointer) {
}

func (mod *tTestModuleC) AsError(num1, num2 uint, str string) error {
	return nil
}

func (mod *tTestModuleC) CBatch(task Task) (unsafe.Pointer, unsafe.Pointer, unsafe.Pointer) {
	if task == Init {
		return unsafe.Pointer(C.module_c_init), nil, unsafe.Pointer(C.module_c_name)
	}
	return nil, nil, nil
}

func (mod *tTestModuleC) SetCData(task Task, data unsafe.Pointer) {
}
