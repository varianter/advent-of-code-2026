#!/usr/bin/env kotlin

import java.io.File
import kotlin.io.readLines

val map = mutableMapOf<String, Int>()

for (id in File("input").readLines()) {
    map[id] = (map[id] ?: 0) + 1
}

println(map.entries.sortedByDescending { e -> e.value }.map { e -> e.key.toInt() }.subList(0, 3).reduce { acc, i -> acc * i })