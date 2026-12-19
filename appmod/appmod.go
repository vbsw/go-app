/*
 *          Copyright 2026, Vitali Baumtrok.
 * Distributed under the Boost Software License, Version 1.0.
 *     (See accompanying file LICENSE or copy at
 *        http://www.boost.org/LICENSE_1_0.txt)
 */

// Package appmod provides C batch processing.
package appmod

// #include <stdlib.h>
// #include "app_module.h"
import "C"
import (
	"strconv"
	"unsafe"
)

// Task represents a procedure to be executed in batch.
type Task int

// Error is returned by Run.
type Error struct {
	Index int
	Num1  uint
	Num2  uint
	Str   string
}

// Module provides abstraction to C functions and its data.
type Module interface {
	AsError(num1, num2 uint, str string) error
	// CBatch returns pointer to C function, C data and C string name.
	CBatch(task Task) (unsafe.Pointer, unsafe.Pointer, unsafe.Pointer)
	SetCData(task Task, data unsafe.Pointer)
}

// Batch holds pointers to functions, data and module names in C.
// Fields Funcs, Data and Names are allocated in C and must be released when no more needed.
type Batch struct {
	Funcs   []unsafe.Pointer
	Data    []unsafe.Pointer
	Names   []unsafe.Pointer
	Modules []Module
}

const (
	Init Task = iota
	Process
	Destroy
	Any
)

const (
	maxIntBits  = uint64(min(unsafe.Sizeof(uint64(0)), unsafe.Sizeof(C.size_t(0))) * 8)
	maxIntSize  = ^uint64(0) >> (64 - maxIntBits)
	maxInt      = int((^uint(0)) >> 1)
	batchChunks = 3
	MaxBatchCap = int(min((maxIntSize/batchChunks)/uint64(unsafe.Sizeof(unsafe.Pointer(nil))), uint64(maxInt)))
	MaxPasses   = int(^uint32(0)>>1) - 2
)

// NewBatch creates and returns new Batch.
func NewBatch(batchCap, modulesCap int) *Batch {
	var batch *Batch
	if batchCap >= 0 {
		if modulesCap >= 0 {
			batch = new(Batch)
			if modulesCap > 0 {
				batch.Modules = make([]Module, 0, modulesCap)
			}
			if batchCap > 0 {
				if batchCap <= MaxBatchCap {
					var funcs, data, names *unsafe.Pointer
					C.app_module_alloc(&funcs, &data, &names, C.size_t(batchCap))
					if funcs != nil {
						batch.Funcs = unsafe.Slice(funcs, batchCap)[:0]
						batch.Data = unsafe.Slice(data, batchCap)[:0]
						batch.Names = unsafe.Slice(names, batchCap)[:0]
					} else {
						panic("C memory allocation failed")
					}
				} else {
					panic("batch capacity overflow")
				}
			}
		} else {
			panic("modules capacity must not be negative")
		}
	} else {
		panic("batch capacity must not be negative")
	}
	return batch
}

// AddModule adds modules to batch.Modules.
func (batch *Batch) AddModule(module ...Module) {
	batch.Modules = append(batch.Modules, module...)
}

// Close releases C memory and nils modules.
func (batch *Batch) Close() {
	if cap(batch.Funcs) > 0 {
		funcs, data, names := batch.Funcs[:1], batch.Data[:1], batch.Names[:1]
		C.app_module_free(&funcs[0], &data[0], &names[0])
		batch.Funcs, batch.Data, batch.Names = nil, nil, nil
	}
	batch.Modules = nil
}

// EnsureCap makes sure capacity is available. If not, memory will be reallocated.
func (batch *Batch) EnsureCap(batchCap, modulesCap int) {
	if batchCap >= 0 {
		if modulesCap >= 0 {
			if cap(batch.Modules) < modulesCap {
				modules := make([]Module, 0, modulesCap)
				batch.Modules = append(modules, batch.Modules...)
			}
			if cap(batch.Funcs) < batchCap {
				var funcs, data, names *unsafe.Pointer
				var ok C.int
				length := len(batch.Funcs)
				if length > 0 {
					funcs, data, names = &batch.Funcs[0], &batch.Data[0], &batch.Names[0]
					C.app_module_realloc(&funcs, &data, &names, C.size_t(length), C.size_t(batchCap), &ok)
				} else {
					C.app_module_alloc(&funcs, &data, &names, C.size_t(batchCap))
					if funcs != nil {
						ok = 1
					}
				}
				if ok == 1 {
					batch.Funcs = unsafe.Slice(funcs, batchCap)[:length]
					batch.Data = unsafe.Slice(data, batchCap)[:length]
					batch.Names = unsafe.Slice(names, batchCap)[:length]
				} else {
					panic("C memory allocation failed")
				}
			}
		} else {
			panic("modules capacity must not be negative")
		}
	} else {
		panic("batch capacity must not be negative")
	}
}

// SetBatch sets functions, data and names for Run. Applies to all when indices empty.
//
// Precondition (in case indices not empty):
//
//	0 <= len(indices) < len(batch.Funcs) && 0 <= indices[i] < len(batch.Modules)
func (batch *Batch) SetBatch(task Task, indices ...int) {
	if len(indices) == 0 {
		length := len(batch.Modules)
		batch.Funcs, batch.Data, batch.Names = batch.Funcs[:length], batch.Data[:length], batch.Names[:length]
		for i := 0; i < length; i++ {
			batch.Funcs[i], batch.Data[i], batch.Names[i] = batch.Modules[i].CBatch(task)
		}
	} else {
		length := len(indices)
		batch.Funcs, batch.Data, batch.Names = batch.Funcs[:length], batch.Data[:length], batch.Names[:length]
		for i, modIndex := range indices {
			batch.Funcs[i], batch.Data[i], batch.Names[i] = batch.Modules[modIndex].CBatch(task)
		}
	}
}

// SetModules sets batch.Modules.
func (batch *Batch) SetModules(module ...Module) {
	batch.Modules = append(batch.Modules[:0], module...)
}

// Run does batch data processing.
func (batch *Batch) Run(passes int) *Error {
	var err *Error
	if passes > 0 && len(batch.Funcs) > 0 {
		if passes <= MaxPasses {
			var err1, err2 C.uint32_t
			var err_idx C.size_t
			var err_str *C.char
			C.app_module_run(&batch.Funcs[0], &batch.Data[0], &batch.Names[0], C.size_t(len(batch.Funcs)), C.int32_t(passes), &err1, &err2, &err_idx, &err_str)
			if err1 != 0 {
				err = new(Error)
				err.Index = int(err_idx)
				err.Num1 = uint(err1)
				err.Num2 = uint(err2)
				if err_str != nil {
					err.Str = C.GoString(err_str)
					C.free(unsafe.Pointer(err_str))
				}
			}
		} else {
			panic("passes count overflow")
		}
	}
	return err
}

// RunInit is abbreviation for SetBatch(Init), Run(passes), Sync() and AsError(modules).
func (batch *Batch) RunInit(passes int) error {
	length := len(batch.Modules)
	batch.Funcs, batch.Data, batch.Names = batch.Funcs[:length], batch.Data[:length], batch.Names[:length]
	for i := 0; i < length; i++ {
		batch.Funcs[i], batch.Data[i], batch.Names[i] = batch.Modules[i].CBatch(Init)
	}
	err := batch.Run(passes)
	if err == nil {
		for i, mod := range batch.Modules {
			mod.SetCData(Init, batch.Data[i])
		}
		return nil
	}
	return err.AsError(batch.Modules)
}

// RunProcess is abbreviation for SetBatch(Process), Run(passes), Sync() and AsError(modules).
func (batch *Batch) RunProcess(passes int) error {
	length := len(batch.Modules)
	batch.Funcs, batch.Data, batch.Names = batch.Funcs[:length], batch.Data[:length], batch.Names[:length]
	for i := 0; i < length; i++ {
		batch.Funcs[i], batch.Data[i], batch.Names[i] = batch.Modules[i].CBatch(Process)
	}
	err := batch.Run(passes)
	if err == nil {
		for i, mod := range batch.Modules {
			mod.SetCData(Process, batch.Data[i])
		}
		return nil
	}
	return err.AsError(batch.Modules)
}

// RunDestroy is abbreviation for SetBatch(Destroy), Run(passes), Sync() and AsError(modules).
func (batch *Batch) RunDestroy(tasks []Task, passes int) error {
	length := len(batch.Modules)
	batch.Funcs, batch.Data, batch.Names = batch.Funcs[:length], batch.Data[:length], batch.Names[:length]
	for i := 0; i < length; i++ {
		batch.Funcs[i], batch.Data[i], batch.Names[i] = batch.Modules[i].CBatch(Destroy)
	}
	err := batch.Run(passes)
	if err == nil {
		for i, mod := range batch.Modules {
			mod.SetCData(Destroy, batch.Data[i])
		}
		return nil
	}
	return err.AsError(batch.Modules)
}

// RunAny is abbreviation for SetBatch(Any), Run(passes), Sync() and AsError(modules).
func (batch *Batch) RunAny(tasks []Task, passes int) error {
	length := len(batch.Modules)
	batch.Funcs, batch.Data, batch.Names = batch.Funcs[:length], batch.Data[:length], batch.Names[:length]
	for i := 0; i < length; i++ {
		batch.Funcs[i], batch.Data[i], batch.Names[i] = batch.Modules[i].CBatch(Any)
	}
	err := batch.Run(passes)
	if err == nil {
		for i, mod := range batch.Modules {
			mod.SetCData(Any, batch.Data[i])
		}
		return nil
	}
	return err.AsError(batch.Modules)
}

// Release releases C memory, like Close(). Returns always nil.
func (batch *Batch) Release() *Batch {
	batch.Close()
	return nil
}

// RemoveBatch removes C functions, data and names from batch.
//
// Precondition (in case indices not empty):
//
//	len(indices) == 0 || len(batch.Funcs) >= len(indices) && indices[i] < indices[i+1] && 0 <= indices[i] < len(batch.Funcs)
func (batch *Batch) RemoveBatch(indices ...int) {
	if len(indices) > 0 {
		var gap, gapFrom, gapTo int
		for _, index := range indices {
			if gapFrom == gapTo {
				gapFrom, gapTo = index, index+1
			} else if gapTo == index {
				gapTo++
			} else if gapTo < index {
				copy(batch.Funcs[gapFrom-gap:], batch.Funcs[gapTo:index])
				copy(batch.Data[gapFrom-gap:], batch.Data[gapTo:index])
				copy(batch.Names[gapFrom-gap:], batch.Names[gapTo:index])
				gap += (gapTo - gapFrom)
				gapFrom, gapTo = index, index+1
			} else {
				panic("indices not in ascending order")
			}
		}
		if gapTo < len(batch.Funcs) {
			copy(batch.Funcs[gapFrom-gap:], batch.Funcs[gapTo:])
			copy(batch.Data[gapFrom-gap:], batch.Data[gapTo:])
			copy(batch.Names[gapFrom-gap:], batch.Names[gapTo:])
		}
		batch.Funcs = batch.Funcs[:len(batch.Funcs)-len(indices)]
		batch.Data = batch.Data[:len(batch.Data)-len(indices)]
		batch.Names = batch.Names[:len(batch.Names)-len(indices)]
	}
}

// RemoveModule removes modules from batch.
//
// Precondition (in case indices not empty):
//
//	len(indices) == 0 || len(batch.Modules) >= len(indices) && indices[i] < indices[i+1] && 0 <= indices[i] < len(batch.Modules)
func (batch *Batch) RemoveModule(indices ...int) {
	if len(indices) > 0 {
		var gap, gapFrom, gapTo int
		for _, index := range indices {
			if gapFrom == gapTo {
				gapFrom, gapTo = index, index+1
			} else if gapTo == index {
				gapTo++
			} else if gapTo < index {
				copy(batch.Modules[gapFrom-gap:], batch.Modules[gapTo:index])
				gap += (gapTo - gapFrom)
				gapFrom, gapTo = index, index+1
			} else {
				panic("indices not in ascending order")
			}
		}
		// move rest of entries (of last chunk) to close the gap
		if gapTo < len(batch.Modules) {
			copy(batch.Modules[gapFrom-gap:], batch.Modules[gapTo:])
		}
		// adjust modLen
		batch.Modules = batch.Modules[:len(batch.Modules)-len(indices)]
	}
}

// Sync writes C data to modules. Applies to all when indices empty.
//
// Precondition (in case indices not empty):
//
//	0 <= len(indices) < len(batch.Data) && 0 <= indices[i] < len(batch.Modules)
func (batch *Batch) Sync(task Task, indices ...int) {
	if len(indices) == 0 {
		for i, mod := range batch.Modules {
			mod.SetCData(task, batch.Data[i])
		}
	} else {
		for i, modIndex := range indices {
			batch.Modules[modIndex].SetCData(task, batch.Data[i])
		}
	}
}

// AsError passes appmod's Error to Module's AsError and returns its result.
//
// Precondition:
//
//	0 <= batchErr.Index < len(modules)
func (batchErr *Error) AsError(modules []Module) error {
	err := modules[batchErr.Index].AsError(batchErr.Num1, batchErr.Num2, batchErr.Str)
	if err != nil {
		return err
	}
	return batchErr
}

// Error converts Error data to string and returns it.
func (batchErr *Error) Error() string {
	var str string
	if batchErr.Num1 < 1000000 {
		str = "out of memory"
	} else {
		str = "unknown"
	}
	str = str + " (" + strconv.FormatInt(int64(batchErr.Num1), 10)
	if batchErr.Num2 == 0 {
		str = str + ")"
	} else {
		str = str + ", " + strconv.FormatInt(int64(batchErr.Num2), 10) + ")"
	}
	if len(batchErr.Str) > 0 {
		str = str + "; " + batchErr.Str
	}
	return str
}
