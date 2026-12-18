#pragma once
#include "byte_io.hpp"
#include <functional>
#include <unordered_map>

namespace dagor::proto {
struct TLV { std::uint16_t type; std::span<const std::uint8_t> value; };
std::vector<std::uint8_t> encode_length_prefixed(std::span<const std::uint8_t> payload);
std::span<const std::uint8_t> decode_length_prefixed(std::span<const std::uint8_t> frame);
std::vector<std::uint8_t> encode_tlv(std::uint16_t type,std::span<const std::uint8_t> value);
TLV decode_tlv(std::span<const std::uint8_t> bytes);
std::vector<std::uint8_t> encode_varint(std::uint64_t value);
std::uint64_t decode_varint(ByteReader& reader);

struct MessageId { std::uint32_t value{}; friend bool operator==(MessageId,MessageId)=default; };
class MessageDispatcher {
 public:
  using Handler=std::function<void(std::span<const std::uint8_t>)>;
  void add(MessageId id,Handler handler);
  bool dispatch(MessageId id,std::span<const std::uint8_t> payload) const;
  void set_unknown(Handler handler){unknown_=std::move(handler);}
 private:
  std::unordered_map<std::uint32_t,Handler> handlers_;
  Handler unknown_;
};
} // namespace dagor::proto
