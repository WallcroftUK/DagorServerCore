#pragma once
#include <cstddef>
#include <cstdint>
#include <span>
#include <utility>
#include <stdexcept>
#include <vector>

namespace dagor::proto {
class ByteReader {
 public:
  explicit ByteReader(std::span<const std::uint8_t> data) noexcept : data_(data) {}
  [[nodiscard]] std::size_t remaining() const noexcept { return data_.size() - offset_; }
  [[nodiscard]] std::size_t position() const noexcept { return offset_; }
  std::uint8_t u8();
  std::uint16_t u16_le();
  std::uint32_t u32_le();
  std::uint64_t u64_le();
  std::span<const std::uint8_t> bytes(std::size_t count);
 private:
  void require(std::size_t count) const;
  std::span<const std::uint8_t> data_;
  std::size_t offset_{};
};

class ByteWriter {
 public:
  void u8(std::uint8_t value);
  void u16_le(std::uint16_t value);
  void u32_le(std::uint32_t value);
  void u64_le(std::uint64_t value);
  void bytes(std::span<const std::uint8_t> value);
  [[nodiscard]] const std::vector<std::uint8_t>& data() const noexcept { return data_; }
  [[nodiscard]] std::vector<std::uint8_t> take() && noexcept { return std::move(data_); }
 private:
  std::vector<std::uint8_t> data_;
};
} // namespace dagor::proto
