#ifndef DAGOR_PROTO_C_H
#define DAGOR_PROTO_C_H
#include <stddef.h>
#include <stdint.h>
#ifdef __cplusplus
extern "C" {
#endif
/* Return 0 on success; buffers are owned by the caller. */
int dagor_proto_frame_encode(const uint8_t* payload,size_t payload_size,uint8_t* output,size_t output_capacity,size_t* output_size);
int dagor_proto_frame_decode(const uint8_t* frame,size_t frame_size,const uint8_t** payload,size_t* payload_size);
/* Returns required bytes including NUL in *output_size. */
int dagor_proto_dump(const uint8_t* bytes,size_t size,char* output,size_t output_capacity,size_t* output_size);
#ifdef __cplusplus
}
#endif
#endif
