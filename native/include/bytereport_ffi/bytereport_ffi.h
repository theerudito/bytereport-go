#ifndef BYTEREPORT_FFI_H
#define BYTEREPORT_FFI_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

enum {
    BYTEREPORT_OK = 0,
    BYTEREPORT_ERROR = 1
};

typedef struct ByteReportBuffer {
    uint8_t *data;
    size_t len;
    size_t capacity;
} ByteReportBuffer;

int32_t bytereport_render_headless(
    const uint8_t *report_ptr,
    size_t report_len,
    const uint8_t *data_ptr,
    size_t data_len,
    const uint8_t *variables_ptr,
    size_t variables_len,
    ByteReportBuffer *output
);

/* Report handle: created by bytereport_report_new, released by bytereport_report_free. */
typedef struct ByteReportReport ByteReportReport;

ByteReportReport *bytereport_report_new(
    const uint8_t *report_ptr,
    size_t report_len
);

void bytereport_report_free(ByteReportReport *report);

int32_t bytereport_report_set_variables_json(
    ByteReportReport *report,
    const uint8_t *json_ptr,
    size_t json_len
);

int32_t bytereport_report_set_variable(
    ByteReportReport *report,
    const uint8_t *name_ptr,
    size_t name_len,
    const uint8_t *json_ptr,
    size_t json_len
);

int32_t bytereport_report_set_data_json(
    ByteReportReport *report,
    const uint8_t *data_ptr,
    size_t data_len
);

int32_t bytereport_report_add_data_source_json(
    ByteReportReport *report,
    const uint8_t *name_ptr,
    size_t name_len,
    const uint8_t *data_ptr,
    size_t data_len
);

int32_t bytereport_report_clear_data(ByteReportReport *report);

int32_t bytereport_report_export_pdf(
    ByteReportReport *report,
    ByteReportBuffer *output
);

int32_t bytereport_report_export_excel(
    ByteReportReport *report,
    ByteReportBuffer *output
);

int32_t bytereport_report_preview_json(
    ByteReportReport *report,
    ByteReportBuffer *output
);

int32_t bytereport_report_export_pdf_signed(
    ByteReportReport *report,
    const uint8_t *pkcs12_ptr,
    size_t pkcs12_len,
    const uint8_t *password_ptr,
    size_t password_len,
    ByteReportBuffer *output
);

#define BYTEREPORT_ABI_VERSION 1

uint32_t bytereport_abi_version(void);
void bytereport_buffer_free(ByteReportBuffer *buffer);
const char *bytereport_last_error_message(void);

#ifdef __cplusplus
}
#endif

#endif
