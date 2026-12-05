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
            for (sy in 0..min(iMax - r - sx, c)) {
                if (rows[r + sy][c + sx] == '.') continue
                if (rows[r + sy + sx][c + sx - sy] == '.') continue
                if (rows[r + sx][c - sy] == '.') continue
                count++
            }
        }
    }
}

println(count)