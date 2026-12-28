# coach

Assess is the tale of what went wrong, as instructions for another author.
Package `coach` tells it at the right time. An author runs one thing,
`manufacture.CoachVehicle`, on whatever file they have, and is told where they
are and what to do next. No guide is read first.

- An empty file is asked for the facts that fix a car, and for the five things
  people know it by.
- A file with its facts and no body is told its kind, and is given a whole
  bare body of that kind, fitted to the facts.
- A file with a body hears at most three things, the worst first. Each is a
  tale, then the number and the place in this file, then whole lines to write.
  What waits is only named.
- A file with nothing wrong at its stage is told what comes next.

How far the author has come is worked out from the file: nothing, a bare body,
openings and glass, parts, finish. A stage hears of itself and of what is still
wrong under it, never of what comes after.

## Is it the car?

A smooth car can still be nobody's. In the parts stage it is held to its own
`known-by`: is the part in the file, is it seen from its side, is it large
enough there to be known. What the body itself carries says what a line does,
under `shows`, and where, under `at`, from 0 at the nose to 1 at the tail. The
line is measured there. The author is told what to look up and what to measure,
and is never given the number.

In the last stage the body is held to `outline`, points the author traced from
the real car's side. Where there are none they are asked for.

## To teach it something

- A new way to go wrong is a row in `cars/tales.yaml`: the finding's code, its
  stage and the four parts. Its place in the file is its place in the order.
- A new kind of car is a file in `cars/`: how it is told from the facts, its
  proportions with their sources, its tales, and a bare body.
- A mend is worked out in `mend.go` and printed whole. Never tell an author to
  work a number out, or to look at a picture.
