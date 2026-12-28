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

/*
 * Writes the report layout (every page's draw list, what the PDF export draws) as
 * UTF-8 JSON into `output`; release it with bytereport_buffer_free. Shape: docs/abi.md.
 * Added to ABI version 5: resolve it as an optional symbol.
 */
int32_t bytereport_report_layout_json(
    ByteReportReport *report,
    ByteReportBuffer *output
);

/*
 * One Digital Signature component to sign. `component_name` is the `name` of the
 * component in the template. For _from_byte the certificate is the PKCS#12 (.p12)
 * bytes; for _from_string it is the base64 text as UTF-8 bytes. A null password
 * with length 0 is the empty password. Pointers only need to live for the call.
 */
typedef struct ByteReportSignatureComponent {
    const uint8_t *component_name_ptr;
    size_t component_name_len;
    const uint8_t *certificate_ptr;
    size_t certificate_len;
    const uint8_t *password_ptr;
    size_t password_len;
} ByteReportSignatureComponent;

int32_t bytereport_report_set_signature_component_from_byte(
    ByteReportReport *report,
    const ByteReportSignatureComponent *items,
    size_t count
);

int32_t bytereport_report_set_signature_component_from_string(
    ByteReportReport *report,
    const ByteReportSignatureComponent *items,
    size_t count
);

int32_t bytereport_report_set_licence(
    ByteReportReport *report,
    const uint8_t *licence_ptr,
    size_t licence_len
);

int32_t bytereport_report_set_licence_from_file(
    ByteReportReport *report,
    const uint8_t *file_ptr,
    size_t file_len
);

#define BYTEREPORT_ABI_VERSION 5

uint32_t bytereport_abi_version(void);
void bytereport_buffer_free(ByteReportBuffer *buffer);
const char *bytereport_last_error_message(void);

#ifdef __cplusplus
}
#endif

#endif
