#!/usr/bin/env kotlin

import java.io.File

var rows = File("input").readLines()

var count = 0

for ([r, row] in rows.withIndex()) {
    for ([c, col] in row.withIndex()) {
        if (col == '.') continue
        if (c >= row.length - 1) continue
        for ([i, v] in row.subSequence(c + 1, row.length).withIndex()) {
            if (v == '.') continue
            val s = i + 1
            if (r + s >= rows.count()) continue
            if (rows[r + s][c + s] == '.') continue
            if (rows[r + s][c] == '.') continue
            count++
        }
    }
}

println(count)