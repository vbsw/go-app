/*
 *          Copyright 2026, Vitali Baumtrok.
 * Distributed under the Boost Software License, Version 1.0.
 *     (See accompanying file LICENSE or copy at
 *        http://www.boost.org/LICENSE_1_0.txt)
 */

package appmod

import (
	"testing"
	"unsafe"
)

func TestEnsureCap(t *testing.T) {
	var batch Batch
	batch.EnsureCap(2, 3)
	if len(batch.Funcs) != 0 || len(batch.Data) != 0 || len(batch.Names) != 0 || len(batch.Modules) != 0 {
		t.Error(len(batch.Funcs), len(batch.Data), len(batch.Names), len(batch.Modules))
	} else if cap(batch.Funcs) != 2 || cap(batch.Data) != 2 || cap(batch.Names) != 2 || cap(batch.Modules) != 3 {
		t.Error(cap(batch.Funcs), cap(batch.Data), cap(batch.Names), cap(batch.Modules))
	} else {
		var x, y, z int
		xPtr, yPtr, zPtr := unsafe.Pointer(&x), unsafe.Pointer(&y), unsafe.Pointer(&z)
		batch.Funcs = append(batch.Funcs, xPtr)
		batch.Data = append(batch.Data, yPtr)
		batch.Names = append(batch.Names, zPtr)
		if batch.Funcs[0] == batch.Data[0] || batch.Data[0] == batch.Names[0] || batch.Funcs[0] == batch.Names[0] {
			t.Error()
		} else {
			var mod0 tTestModule0
			batch.Modules = append(batch.Modules, &mod0)
			batch.EnsureCap(3, 4)
			if batch.Funcs[0] != xPtr || batch.Data[0] != yPtr || batch.Names[0] != zPtr || batch.Modules[0] != &mod0 {
				t.Error()
			}
		}
	}
	batch.Close()
}

func TestRemoveModule(t *testing.T) {
	var batch Batch
	modA, modB, modC := Module(new(tTestModuleA)), Module(new(tTestModuleB)), Module(new(tTestModuleC))
	batch.AddModule(modA, modB, modC, modA, modB, modC, modA, modB, modC)
	if len(batch.Modules) != 9 {
		t.Error()
	} else {
		batch.RemoveModule(1, 3, 4, 5)
		if len(batch.Modules) != 5 {
			t.Error(len(batch.Modules))
		} else if batch.Modules[0] != modA || batch.Modules[1] != modC || batch.Modules[2] != modA || batch.Modules[3] != modB {
			t.Error()
		} else {
			batch.RemoveModule(0, 4)
			if len(batch.Modules) != 3 {
				t.Error(len(batch.Modules))
			} else {
				batch.RemoveModule(0, 1, 2)
				if len(batch.Modules) != 0 {
					t.Error(len(batch.Modules))
				}
			}
		}
	}
	batch.Close()
}

func TestRemoveBatch(t *testing.T) {
	var batch Batch
	batch.EnsureCap(9, 9)
	modA, modB, modC := Module(new(tTestModuleA)), Module(new(tTestModuleB)), Module(new(tTestModuleC))
	batch.AddModule(modA, modB, modC, modA, modB, modC, modA, modB, modC)
	batch.SetBatch(Init)
	if len(batch.Funcs) != 9 || len(batch.Data) != 9 || len(batch.Names) != 9 {
		t.Error(len(batch.Funcs))
	} else {
		funcA, funcB, funcC := batch.Funcs[0], batch.Funcs[1], batch.Funcs[2]
		nameA, nameB, nameC := batch.Names[0], batch.Names[1], batch.Names[2]
		batch.RemoveBatch(1, 3, 4, 5)
		if len(batch.Funcs) != 5 || len(batch.Data) != 5 || len(batch.Names) != 5 {
			t.Error(len(batch.Funcs))
		} else if batch.Funcs[0] != funcA || batch.Funcs[1] != funcC || batch.Funcs[2] != funcA || batch.Funcs[3] != funcB {
			t.Error()
		} else if batch.Names[0] != nameA || batch.Names[1] != nameC || batch.Names[2] != nameA || batch.Names[3] != nameB {
			t.Error()
		} else {
			batch.RemoveBatch(0, 4)
			if len(batch.Funcs) != 3 || len(batch.Data) != 3 || len(batch.Names) != 3 {
				t.Error(len(batch.Funcs))
			} else {
				batch.RemoveBatch(0, 1, 2)
				if len(batch.Funcs) != 0 || len(batch.Data) != 0 || len(batch.Names) != 0 {
					t.Error(len(batch.Funcs))
				}
			}
		}
	}
	batch.Close()
}
