# Several orders placed together

A customer often has several orders that are of no use one without the others. `place ORDER ORDER...`, with as many as we want, places them all: one after another, in the order in which they are written, each as `place` does it alone, and it writes what each one writes.

They go together: at the first that has an error, the command writes only that error, and none of them is placed. One that has to wait is not an error, and the next ones go on.
