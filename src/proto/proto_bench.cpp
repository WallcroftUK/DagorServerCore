#include "byte_io.hpp"
#include "dump.hpp"
#include "framing.hpp"
#include <array>
#include <algorithm>
#include <chrono>
#include <cstdint>
#include <iostream>
#include <string_view>
#include <span>

int main(int argc,char** argv){
  constexpr std::array<std::uint8_t,5> sample{0x01,0x02,0x7f,0x80,0xff};
  auto frame=dagor::proto::encode_length_prefixed(sample);auto decoded=dagor::proto::decode_length_prefixed(frame);
  if(!std::equal(sample.begin(),sample.end(),decoded.begin(),decoded.end())){std::cerr<<"round-trip failed\n";return 1;}
  if(argc>1&&std::string_view(argv[1])=="--self-test"){std::cout<<"proto self-test passed\n";return 0;}
  constexpr std::size_t iterations=1'000'000;auto start=std::chrono::steady_clock::now();std::size_t bytes=0;
  for(std::size_t i=0;i<iterations;++i){auto f=dagor::proto::encode_length_prefixed(sample);bytes+=dagor::proto::decode_length_prefixed(f).size();}
  auto elapsed=std::chrono::duration<double>(std::chrono::steady_clock::now()-start).count();
  std::cout<<"iterations="<<iterations<<" payload_bytes="<<bytes<<" seconds="<<elapsed<<"\n"<<dagor::proto::hex_ascii_dump(sample);
}
