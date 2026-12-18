#include "byte_io.hpp"
namespace dagor::proto {
void ByteReader::require(std::size_t n) const { if (n > remaining()) throw std::out_of_range("packet truncated"); }
std::uint8_t ByteReader::u8(){require(1);return data_[offset_++];}
std::uint16_t ByteReader::u16_le(){auto b=bytes(2);return static_cast<std::uint16_t>(b[0]|(std::uint16_t(b[1])<<8));}
std::uint32_t ByteReader::u32_le(){auto b=bytes(4);return std::uint32_t(b[0])|(std::uint32_t(b[1])<<8)|(std::uint32_t(b[2])<<16)|(std::uint32_t(b[3])<<24);}
std::uint64_t ByteReader::u64_le(){auto b=bytes(8);std::uint64_t v=0;for(unsigned i=0;i<8;++i)v|=std::uint64_t(b[i])<<(8*i);return v;}
std::span<const std::uint8_t> ByteReader::bytes(std::size_t n){require(n);auto out=data_.subspan(offset_,n);offset_+=n;return out;}
void ByteWriter::u8(std::uint8_t v){data_.push_back(v);}
void ByteWriter::u16_le(std::uint16_t v){u8(v&0xff);u8((v>>8)&0xff);}
void ByteWriter::u32_le(std::uint32_t v){for(unsigned i=0;i<4;++i)u8((v>>(8*i))&0xff);}
void ByteWriter::u64_le(std::uint64_t v){for(unsigned i=0;i<8;++i)u8((v>>(8*i))&0xff);}
void ByteWriter::bytes(std::span<const std::uint8_t> b){data_.insert(data_.end(),b.begin(),b.end());}
} // namespace dagor::proto
