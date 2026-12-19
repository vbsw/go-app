/*
 *          Copyright 2026, Vitali Baumtrok.
 * Distributed under the Boost Software License, Version 1.0.
 *     (See accompanying file LICENSE or copy at
 *        http://www.boost.org/LICENSE_1_0.txt)
 */

#include <string.h>  // memcpy, memset
#include <stdlib.h>  // free
#include <stdbool.h> // bool
#include "app_module.h"

#define MAX_CAP ((SIZE_MAX / 3) / sizeof(void*))


// public use -----------

typedef struct {
	void **data, **names;
	char *err_str;
	size_t length, index;
	uint32_t err1, err2;
	int32_t pass;
} app_module_func_params_t;


// module use -----------

typedef void (*app_module_func_t)(app_module_func_params_t *params);

void app_module_alloc(void ***const funcs, void ***const data, void ***const names, const size_t cap) {
	if (cap > 0 && cap <= MAX_CAP) {
		const size_t size_new = cap * 3 * sizeof(void*);
		void **const memory_new = malloc(size_new);
		if (memory_new) {
			memset(memory_new, 0, size_new);
			*funcs = memory_new, *data = &memory_new[cap], *names = &memory_new[cap*2];
		}
	}
}

void app_module_realloc(void ***const funcs, void ***const data, void ***const names, const size_t len, const size_t cap, int *const ok) {
	if (cap > 0 && cap <= MAX_CAP) {
		const size_t size_new = cap * 3 * sizeof(void*);
		void **const memory_new = malloc(size_new);
		if (memory_new) {
			memset(memory_new, 0, size_new);
			if (len) {
				const size_t len_size = len * sizeof(void*);
				memcpy( memory_new,        *funcs, len_size);
				memcpy(&memory_new[cap],   *data,  len_size);
				memcpy(&memory_new[cap*2], *names, len_size);
				free(*funcs); // frees also data, names
			}
			*funcs = memory_new, *data = &memory_new[cap], *names = &memory_new[cap*2];
			*ok = 1;
		}
	}
}

void app_module_run(void **const funcs, void **const data, void **const names, const size_t len, const int32_t passes, uint32_t *const err1, uint32_t *const err2, size_t *const err_idx, char **const err_str) {
	app_module_func_params_t params = {data, names, NULL, len, 0, 0, 0, 0};
	// main
	for (params.pass = 0; params.pass < passes && !params.err1; params.pass++) {
		for (params.index = 0; params.index < len && !params.err1; params.index++) {
			const app_module_func_t func = (app_module_func_t)funcs[params.index];
			if (func) {
				*err_idx = params.index;
				func(&params);
			}
		}
	}
	// error handling
	if (params.err1) {
		params.pass = -params.pass; // convert back: -(params.pass+1)
		if (params.pass == -1)
			params.index = *err_idx;
		else
			params.index = len - 1;
		while (true) {
			const app_module_func_t func = (app_module_func_t)funcs[params.index];
			if (func)
				func(&params);
			if (params.index > 0)
				params.index--;
			else
				break;
		}
		*err1 = params.err1;
		*err2 = params.err2;
		*err_str = params.err_str;
	}
}

void app_module_free(void **const funcs, void **const data, void **const names) {
	if (funcs)
		free(funcs); // frees also data, names
}
