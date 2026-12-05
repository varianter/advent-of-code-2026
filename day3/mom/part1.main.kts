#!/usr/bin/env kotlin

import java.io.File
import kotlin.math.min

var rows = File("input").readLines()

var iMax = rows.count() - 1
var count = 0

for (r in 0..<iMax) {
    for (c in 0..<iMax) {
        if (rows[r][c] == '.') continue
        for (sx in 1..min(iMax - c, iMax - r)) {
            if (rows[r][c + sx] == '.') continue
            if (rows[r + sx][c + sx] == '.') continue
            if (rows[r + sx][c] == '.') continue
            count++
        }
    }
}

println(count)