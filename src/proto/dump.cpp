#include "dump.hpp"
#include <iomanip>
#include <sstream>
namespace dagor::proto {
std::string hex_ascii_dump(std::span<const std::uint8_t> b){std::ostringstream o;for(std::size_t base=0;base<b.size();base+=16){o<<std::hex<<std::setw(8)<<std::setfill('0')<<base<<"  ";for(std::size_t i=0;i<16;++i){if(base+i<b.size())o<<std::setw(2)<<unsigned(b[base+i])<<' ';else o<<"   ";}o<<" |";for(std::size_t i=0;i<16&&base+i<b.size();++i){auto c=b[base+i];o<<char(c>=32&&c<127?c:'.');}o<<"|\n";}return o.str();}
} // namespace dagor::proto
