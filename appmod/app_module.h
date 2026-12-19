/*
 *          Copyright 2026, Vitali Baumtrok.
 * Distributed under the Boost Software License, Version 1.0.
 *     (See accompanying file LICENSE or copy at
 *        http://www.boost.org/LICENSE_1_0.txt)
 */

#ifndef APP_MODULE_H
#define APP_MODULE_H

#include <stddef.h> // size_t
#include <stdint.h> // uint32_t

#ifdef __cplusplus
extern "C" {
#endif

typedef struct {
	void **data, **names;
	char *err_str;
	size_t length, index;
	uint32_t err1, err2;
	int32_t pass;
} app_module_func_params_t;

typedef void (*app_module_func_t)(app_module_func_params_t *params);

void app_module_alloc(void ***funcs, void ***data, void ***names, size_t cap);
void app_module_realloc(void ***funcs, void ***data, void ***names, size_t len, size_t cap, int *ok);
void app_module_run(void **funcs, void **data, void **names, size_t len, int32_t passes, uint32_t *err1, uint32_t *err2, size_t *err_idx, char **err_str);
void app_module_free(void **funcs, void **data, void **names);

#ifdef __cplusplus
}
#endif

#endif /* APP_MODULE_H */
