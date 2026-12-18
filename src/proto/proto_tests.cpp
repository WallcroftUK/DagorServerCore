#ifdef NDEBUG
#undef NDEBUG
#endif
#include "byte_io.hpp"
#include "dump.hpp"
#include "framing.hpp"
#include "dagor_proto_c.h"
#include <array>
#include <algorithm>
#include <cassert>
#include <cstdint>
#include <stdexcept>
#include <vector>

int main(){
  using namespace dagor::proto;
  const std::array<std::uint8_t,4> payload{0x00,0x7f,0x80,0xff};
  const auto frame=encode_length_prefixed(payload);
  const auto view=decode_length_prefixed(frame);
  assert(view.size()==payload.size()&&std::equal(view.begin(),view.end(),payload.begin()));
  bool truncated=false;try{ByteReader r(std::span<const std::uint8_t>(frame).first(3));(void)r.u32_le();}catch(const std::out_of_range&){truncated=true;}assert(truncated);
  auto tlv=encode_tlv(42,payload);auto parsed=decode_tlv(tlv);assert(parsed.type==42&&parsed.value.size()==payload.size());
  auto encoded=encode_varint(987654321);ByteReader vr(encoded);assert(decode_varint(vr)==987654321&&vr.remaining()==0);
  bool overflow=false;try{const std::array<std::uint8_t,10> bad{0x80,0x80,0x80,0x80,0x80,0x80,0x80,0x80,0x80,0x02};ByteReader r(bad);(void)decode_varint(r);}catch(const std::overflow_error&){overflow=true;}assert(overflow);
  int known=0,unknown=0;MessageDispatcher d;d.add({7},[&](auto){++known;});d.set_unknown([&](auto){++unknown;});assert(d.dispatch({7},payload));assert(!d.dispatch({8},payload));assert(known==1&&unknown==1);
  std::size_t needed=0;assert(dagor_proto_frame_encode(payload.data(),payload.size(),nullptr,0,&needed)==2&&needed==8);std::vector<std::uint8_t> cframe(needed);assert(dagor_proto_frame_encode(payload.data(),payload.size(),cframe.data(),cframe.size(),&needed)==0);
  const std::uint8_t* cpayload=nullptr;std::size_t cpayload_size=0;assert(dagor_proto_frame_decode(cframe.data(),cframe.size(),&cpayload,&cpayload_size)==0);assert(cpayload_size==payload.size()&&std::equal(cpayload,cpayload+cpayload_size,payload.begin()));
  std::size_t text_needed=0;assert(dagor_proto_dump(payload.data(),payload.size(),nullptr,0,&text_needed)==2&&text_needed>1);std::vector<char> text(text_needed);assert(dagor_proto_dump(payload.data(),payload.size(),text.data(),text.size(),&text_needed)==0);
  return 0;
}
