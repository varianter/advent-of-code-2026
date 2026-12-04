#!/usr/bin/env kotlin

import java.io.File

val d = mapOf(
    'r' to mapOf('r' to 6, 'o' to 1, 'y' to 2, 'g' to 3, 'b' to 4, 'v' to 5),
    'o' to mapOf('o' to 6, 'y' to 1, 'g' to 2, 'b' to 3, 'v' to 4, 'r' to 5),
    'y' to mapOf('y' to 6, 'g' to 1, 'b' to 2, 'v' to 3, 'r' to 4, 'o' to 5),
    'g' to mapOf('g' to 6, 'b' to 1, 'v' to 2, 'r' to 3, 'o' to 4, 'y' to 5),
    'b' to mapOf('b' to 6, 'v' to 1, 'r' to 2, 'o' to 3, 'y' to 4, 'g' to 5),
    'v' to mapOf('v' to 6, 'r' to 1, 'o' to 2, 'y' to 3, 'g' to 4, 'b' to 5)
)

var p = 'r'
var dist = 0
var ws = File("input").readLines()[0].toMutableList()
while (ws.isNotEmpty()) {
    println(ws)
    val cand = d[p]!!
    for ((key, value) in cand.entries.sortedByDescending { e -> e.value }) {
       if ( ws.contains(key)) {
           p = key
           dist += value
           ws.removeAt(ws.indexOf(key))
           break
       }
    }
}
println(dist)