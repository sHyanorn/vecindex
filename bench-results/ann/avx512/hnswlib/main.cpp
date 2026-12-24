// hnswlib over a set of bench/ and a graph that bench/py/annbench.py saved.
// For each line "ef reps" on stdin it searches every query reps times and
// prints ef, recall@10, microseconds and distances per query, and the right
// hits of each query as digits.
//
// usage: hnswlib-avx2 DIR GRAPH angular|euclidean count|time
#include <fcntl.h>
#include <sys/mman.h>
#include <sys/stat.h>

#include <chrono>
#include <cmath>
#include <cstdio>
#include <string>
#include <vector>

#include "hnswlib.h"

static size_t distances;
static hnswlib::DISTFUNC<float> kernel;
static float counted(const void *a, const void *b, const void *p) {
    distances++;
    return kernel(a, b, p);
}

struct Matrix {  // a file of bench/ann/file.go: 8 bytes of magic, rows, columns, values
    size_t rows, cols;
    const char *values;
    explicit Matrix(const std::string &path) {
        int f = open(path.c_str(), O_RDONLY);
        struct stat st;
        if (f < 0 || fstat(f, &st)) throw std::runtime_error(path);
        auto m = (const char *) mmap(nullptr, st.st_size, PROT_READ, MAP_PRIVATE, f, 0);
        rows = ((const size_t *) m)[1], cols = ((const size_t *) m)[2], values = m + 24;
    }
};

int main(int argc, char **argv) {
    if (argc != 5) return 2;
    std::string dir = argv[1];
    bool l2 = std::string(argv[3]) == "euclidean", count = std::string(argv[4]) == "count";
    Matrix train(dir + "/train.f32"), test(dir + "/test.f32"), truth(dir + "/truth-dist.f64");
    size_t n = test.rows, dim = test.cols;
    hnswlib::SpaceInterface<float> *space;
    if (l2) space = new hnswlib::L2Space(dim); else space = new hnswlib::InnerProductSpace(dim);
    hnswlib::HierarchicalNSW<float> index(space, argv[2], false, train.rows);
    if (count) kernel = index.fstdistfunc_, index.fstdistfunc_ = counted;
    auto x = (const float *) train.values;
    std::vector<float> q((const float *) test.values, (const float *) test.values + n * dim);
    puts("ready");
    fflush(stdout);
    int ef, reps;
    while (scanf("%d %d", &ef, &reps) == 2) {
        index.setEf(ef);
        distances = 0;
        std::vector<size_t> ids(n * 10);
        std::chrono::nanoseconds spent(0);
        for (int r = 0; r < reps; r++)
            for (size_t i = 0; i < n; i++) {
                auto start = std::chrono::steady_clock::now();
                auto hits = index.searchKnn(&q[i * dim], 10);
                for (size_t k = hits.size(); k-- > 0; hits.pop()) ids[i * 10 + k] = hits.top().second;
                spent += std::chrono::steady_clock::now() - start;
            }
        size_t right = 0;
        std::string each;
        for (size_t i = 0; i < n; i++) {
            int found = 0;
            for (size_t k = 0; k < 10; k++) {
                double s = 0;
                for (size_t j = 0; j < dim; j++) {
                    double a = q[i * dim + j], b = x[ids[i * 10 + k] * dim + j];
                    s += l2 ? (a - b) * (a - b) : a * b;
                }
                found += (l2 ? std::sqrt(s) : 1 - s) <= ((const double *) truth.values)[i * truth.cols + 9] + 1e-3;
            }
            right += found;
            each += found == 10 ? 'X' : char('0' + found);
        }
        double calls = double(n) * reps;
        printf("%d %.4f %.2f %.1f %s\n", ef, right / (10.0 * n), spent.count() / calls / 1000, distances / calls, count ? each.c_str() : "-");
        fflush(stdout);
    }
}
