#include "dagor_proto_c.h"
#include "dump.hpp"
#include "framing.hpp"
#include <algorithm>
#include <cstring>
extern "C" int dagor_proto_frame_encode(const uint8_t* p,size_t n,uint8_t* out,size_t cap,size_t* out_n){try{if(!out_n||(!p&&n))return 1;auto frame=dagor::proto::encode_length_prefixed({p,n});*out_n=frame.size();if(!out||cap<frame.size())return 2;std::memcpy(out,frame.data(),frame.size());return 0;}catch(...){return 1;}}
extern "C" int dagor_proto_frame_decode(const uint8_t* f,size_t n,const uint8_t** p,size_t* p_n){try{if(!f||!p||!p_n)return 1;auto view=dagor::proto::decode_length_prefixed({f,n});*p=view.data();*p_n=view.size();return 0;}catch(...){return 1;}}
extern "C" int dagor_proto_dump(const uint8_t* p,size_t n,char* out,size_t cap,size_t* out_n){try{if((!p&&n)||!out_n)return 1;auto text=dagor::proto::hex_ascii_dump({p,n});*out_n=text.size()+1;if(!out||cap<*out_n)return 2;std::memcpy(out,text.c_str(),*out_n);return 0;}catch(...){return 1;}}
