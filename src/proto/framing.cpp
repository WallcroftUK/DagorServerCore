#include "framing.hpp"
#include <limits>
namespace dagor::proto {
std::vector<std::uint8_t> encode_length_prefixed(std::span<const std::uint8_t> p){if(p.size()>std::numeric_limits<std::uint32_t>::max())throw std::length_error("frame too large");ByteWriter w;w.u32_le(static_cast<std::uint32_t>(p.size()));w.bytes(p);return std::move(w).take();}
std::span<const std::uint8_t> decode_length_prefixed(std::span<const std::uint8_t> f){ByteReader r(f);auto n=r.u32_le();if(n!=r.remaining())throw std::invalid_argument("length prefix does not match frame size");return r.bytes(n);}
std::vector<std::uint8_t> encode_tlv(std::uint16_t t,std::span<const std::uint8_t> v){if(v.size()>std::numeric_limits<std::uint32_t>::max())throw std::length_error("TLV value too large");ByteWriter w;w.u16_le(t);w.u32_le(static_cast<std::uint32_t>(v.size()));w.bytes(v);return std::move(w).take();}
TLV decode_tlv(std::span<const std::uint8_t> b){ByteReader r(b);auto t=r.u16_le();auto n=r.u32_le();auto v=r.bytes(n);if(r.remaining())throw std::invalid_argument("trailing bytes after TLV");return {t,v};}
std::vector<std::uint8_t> encode_varint(std::uint64_t v){std::vector<std::uint8_t> out;while(v>=0x80){out.push_back(static_cast<std::uint8_t>(v)|0x80);v>>=7;}out.push_back(static_cast<std::uint8_t>(v));return out;}
std::uint64_t decode_varint(ByteReader& r){std::uint64_t value=0;for(unsigned i=0;i<10;++i){auto b=r.u8();if(i==9&&(b&0xfe))throw std::overflow_error("varint overflow");value|=std::uint64_t(b&0x7f)<<(7*i);if(!(b&0x80))return value;}throw std::overflow_error("varint too long");}
void MessageDispatcher::add(MessageId id,Handler h){if(!h)throw std::invalid_argument("handler is empty");handlers_.insert_or_assign(id.value,std::move(h));}
bool MessageDispatcher::dispatch(MessageId id,std::span<const std::uint8_t> p)const{auto i=handlers_.find(id.value);if(i!=handlers_.end()){i->second(p);return true;}if(unknown_){unknown_(p);return false;}return false;}
} // namespace dagor::proto
