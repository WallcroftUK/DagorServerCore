#pragma once
#include <cstdint>
#include <span>
#include <string>
namespace dagor::proto { std::string hex_ascii_dump(std::span<const std::uint8_t> bytes); }
