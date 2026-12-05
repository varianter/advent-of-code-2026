#!/usr/bin/env kotlin

import java.io.File

var rows = File("input").readLines()

var maxS = rows[0].length - 1

var count = 0

for ([r, row] in rows.withIndex()) {
    for ([c, col] in row.withIndex()) {
        if (col == '.') continue
        for (sx in 1..(maxS - c)) {
            for (sy in 0..(rows.count() - r)) {
                if (r + sy >= rows.count()) continue
                val v = rows[r + sy][c + sx]
                if (v == '.') continue
                if (r + sy + sx >= rows.count()) continue
                if (c + sx - sy < 0) continue
                if (r + sx >= rows.count()) continue
                if (c - sy < 0) continue
                if (rows[r + sy + sx][c + sx - sy] == '.') continue
                if (rows[r + sx][c - sy] == '.') continue
                count++
            }
        }
    }
}

println(count)