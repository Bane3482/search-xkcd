# Each block of the Go coverage profile gives its statement count and hit count.
NR > 1 {
    file = $1
    sub(/:[0-9].*/, "", file)
    statements[file] += $2
    if ($3 > 0) covered[file] += $2
}
END {
    for (file in statements) {
        if (2 * covered[file] < statements[file]) {
            printf "%s: %.1f%% coverage (minimum 50%%)\n", file, 100 * covered[file] / statements[file]
            failed = 1
        }
    }
    exit failed
}
