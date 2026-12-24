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

/* Report handle: created by bytereport_report_new, released by bytereport_report_free. */
typedef struct ByteReportReport ByteReportReport;

ByteReportReport *bytereport_report_new(void);

int32_t bytereport_report_load_report(
    ByteReportReport *report,
    const uint8_t *template_ptr,
    size_t template_len
);

void bytereport_report_free(ByteReportReport *report);

int32_t bytereport_report_set_variables(
    ByteReportReport *report,
    const uint8_t *json_ptr,
    size_t json_len
);

int32_t bytereport_report_clear_variables(ByteReportReport *report);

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

int32_t bytereport_report_set_data_source_from_json(
    ByteReportReport *report,
    const uint8_t *name_ptr,
    size_t name_len,
    const uint8_t *json_ptr,
    size_t json_len
);

int32_t bytereport_report_set_data_sources_from_json(
    ByteReportReport *report,
    size_t count,
    const uint8_t *const *names,
    const size_t *name_lens,
    const uint8_t *const *jsons,
    const size_t *json_lens
);

int32_t bytereport_report_clear_data(ByteReportReport *report);

int32_t bytereport_report_export_to_pdf(
    ByteReportReport *report,
    ByteReportBuffer *output
);

int32_t bytereport_report_export_to_excel(
    ByteReportReport *report,
    ByteReportBuffer *output
);


#define BYTEREPORT_ABI_VERSION 5

uint32_t bytereport_abi_version(void);
void bytereport_buffer_free(ByteReportBuffer *buffer);
const char *bytereport_last_error_message(void);

#ifdef __cplusplus
}
#endif

#endif
