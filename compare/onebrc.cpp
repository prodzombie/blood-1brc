#include <algorithm>
#include <atomic>
#include <bit>
#include <cstdint>
#include <cstring>
#include <fcntl.h>
#include <iostream>
#include <map>
#include <string_view>
#include <sys/mman.h>
#include <sys/stat.h>
#include <thread>
#include <unistd.h>
#include <vector>

using namespace std;

struct Station {
    string_view name;
    int64_t sum = 0, count = 0, low = 999, high = -999;
};

pair<size_t, uint64_t> key(string_view data, size_t at) {
    uint64_t hash = 0;
    while (at + 8 <= data.size()) {
        uint64_t word;
        memcpy(&word, data.data() + at, 8);
        if constexpr (endian::native == endian::big) word = __builtin_bswap64(word);
        auto diff = word ^ 0x3b3b3b3b3b3b3b3bULL;
        auto hits = (diff - 0x0101010101010101ULL) & ~diff & 0x8080808080808080ULL;
        if (hits) {
            auto shift = countr_zero(hits) & 56;
            return {at + shift / 8, hash * 31 ^ (word & ((1ULL << shift) - 1))};
        }
        hash = hash * 31 ^ word;
        at += 8;
    }
    uint64_t tail = 0;
    auto end = at;
    while (data[end] != ';') {
        tail |= uint64_t(uint8_t(data[end])) << ((end - at) * 8);
        ++end;
    }
    return {end, hash * 31 ^ tail};
}

vector<Station> scan(string_view data, size_t i, size_t end) {
    vector<Station> table(16384);
    while (i < end) {
        auto [sep, hash] = key(data, i);
        auto name = data.substr(i, sep - i);
        i = sep + 1;
        bool neg = data[i] == '-';
        i += neg;
        int64_t value = 0;
        if (data[i + 1] != '.') value = (data[i++] - '0') * 100;
        value += (data[i] - '0') * 10 + data[i + 2] - '0';
        if (neg) value = -value;
        i += 4;
        auto slot = hash * 0x9e3779b97f4a7c15ULL >> 50;
        while (table[slot].count && table[slot].name != name) slot = (slot + 1) & 16383;
        auto &s = table[slot];
        if (!s.count) s.name = name;
        ++s.count;
        s.sum += value;
        s.low = min(s.low, value);
        s.high = max(s.high, value);
    }
    vector<Station> partial;
    for (auto &s : table) if (s.count) partial.push_back(s);
    return partial;
}

string decimal(int64_t n) {
    if (n < 0) return "-" + decimal(-n);
    return to_string(n / 10) + "." + to_string(n % 10);
}

int main(int argc, char **argv) {
    if (argc != 2) return 2;
    int fd = open(argv[1], O_RDONLY);
    struct stat st;
    if (fd < 0 || fstat(fd, &st)) return 1;
    auto base = mmap(nullptr, st.st_size, PROT_READ, MAP_PRIVATE, fd, 0);
    close(fd);
    if (base == MAP_FAILED) return 1;
    string_view data(static_cast<const char *>(base), st.st_size);
    size_t chunks = min<size_t>(128, data.size() / 1000000);
    if (chunks < 8) chunks = 1;
    auto boundary = [&](size_t i) {
        size_t at = i * data.size() / chunks;
        while (at && at < data.size() && data[at - 1] != '\n') ++at;
        return at;
    };
    vector<vector<Station>> partials(chunks);
    atomic<size_t> next = 0;
    vector<thread> workers;
    auto count = min<size_t>(chunks, max(1u, thread::hardware_concurrency()));
    for (size_t w = 0; w < count; ++w) {
        workers.emplace_back([&] {
            for (;;) {
                size_t i = next.fetch_add(1);
                if (i >= chunks) break;
                partials[i] = scan(data, boundary(i), boundary(i + 1));
            }
        });
    }
    for (auto &worker : workers) worker.join();
    map<string_view, Station> totals;
    for (auto &part : partials) {
        for (auto &s : part) {
            auto &t = totals[s.name];
            t.sum += s.sum;
            t.count += s.count;
            t.low = min(t.low, s.low);
            t.high = max(t.high, s.high);
        }
    }
    cout << "{";
    bool first = true;
    for (auto &[name, s] : totals) {
        if (!first) cout << ", ";
        first = false;
        auto mean = (s.sum + 1000 * s.count + s.count / 2) / s.count - 1000;
        cout << name << "=" << decimal(s.low) << "/" << decimal(mean) << "/" << decimal(s.high);
    }
    cout << "}\n";
    munmap(base, st.st_size);
}
