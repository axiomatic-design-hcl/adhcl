design "junctions" {
  boundary = "A design whose child scopes show each junction rule of the workbench"
}

need "served" {
  statement = "The outcome that the user needs"
}

fr "a" {
  need      = [need.served]
  statement = "Root requirement whose children hold an open three-DP cycle"
}

fr "b" {
  need      = [need.served]
  statement = "Root requirement whose children hold a closed two-DP cycle"
}

fr "c" {
  need      = [need.served]
  statement = "Root requirement whose children hold a cross effect and an unknown cell"
}

fr "d" {
  need      = [need.served]
  statement = "Root requirement whose child has an ineffective control"
}

dp "a" {
  controls       = [fr.a]
  responsibility = "Root mechanism for a"
  decision       = "selected"
}

dp "b" {
  controls       = [fr.b]
  responsibility = "Root mechanism for b"
  decision       = "selected"
}

dp "c" {
  controls       = [fr.c]
  responsibility = "Root mechanism for c"
  decision       = "selected"
}

dp "d" {
  controls       = [fr.d]
  responsibility = "Root mechanism for d"
  decision       = "selected"
}

influence {
  from      = [dp.a]
  to        = fr.a
  effect    = "material"
  mechanism = "The root mechanism for a sets requirement a"
}

influence {
  from      = [dp.b]
  to        = fr.b
  effect    = "material"
  mechanism = "The root mechanism for b sets requirement b"
}

influence {
  from      = [dp.c]
  to        = fr.c
  effect    = "material"
  mechanism = "The root mechanism for c sets requirement c"
}

influence {
  from      = [dp.d]
  to        = fr.d
  effect    = "material"
  mechanism = "The root mechanism for d sets requirement d"
}

cells "root_others" {
  scope    = design.junctions
  unlisted = "none"
  because  = "The root mechanisms are independent"
}

fr "a1" {
  parent    = dp.a
  statement = "First requirement of the open cycle"
}

fr "a2" {
  parent    = dp.a
  statement = "Second requirement of the open cycle"
}

fr "a3" {
  parent    = dp.a
  statement = "Third requirement of the open cycle"
}

fr "a4" {
  parent    = dp.a
  statement = "Requirement outside the open cycle"
}

dp "a1" {
  controls       = [fr.a1]
  responsibility = "First mechanism of the open cycle"
  decision       = "selected"
}

dp "a2" {
  controls       = [fr.a2]
  responsibility = "Second mechanism of the open cycle"
  decision       = "selected"
}

dp "a3" {
  controls       = [fr.a3]
  responsibility = "Third mechanism of the open cycle"
  decision       = "selected"
}

dp "a4" {
  controls       = [fr.a4]
  responsibility = "Mechanism outside the open cycle"
  decision       = "selected"
}

influence {
  from      = [dp.a1]
  to        = fr.a1
  effect    = "material"
  mechanism = "Diagonal a1"
}

influence {
  from      = [dp.a2]
  to        = fr.a2
  effect    = "material"
  mechanism = "Diagonal a2"
}

influence {
  from      = [dp.a3]
  to        = fr.a3
  effect    = "material"
  mechanism = "Diagonal a3"
}

influence {
  from      = [dp.a4]
  to        = fr.a4
  effect    = "material"
  mechanism = "Diagonal a4"
}

influence {
  from      = [dp.a1]
  to        = fr.a2
  effect    = "material"
  mechanism = "The first mechanism feeds the second requirement"
}

influence {
  from      = [dp.a2]
  to        = fr.a3
  effect    = "material"
  mechanism = "The second mechanism feeds the third requirement"
}

influence {
  from      = [dp.a3]
  to        = fr.a1
  effect    = "material"
  mechanism = "The third mechanism feeds the first requirement"
}

influence {
  from      = [dp.a2]
  to        = fr.a1
  effect    = "material"
  mechanism = "The second mechanism also feeds the first requirement"
}

influence {
  from      = [dp.a4]
  to        = fr.a1
  effect    = "material"
  mechanism = "The outside mechanism feeds the first requirement"
}

fr "b1" {
  parent    = dp.b
  statement = "First requirement of the closed cycle"
}

fr "b2" {
  parent    = dp.b
  statement = "Second requirement of the closed cycle"
}

dp "b1" {
  controls       = [fr.b1]
  responsibility = "First mechanism of the closed cycle"
  decision       = "selected"
}

dp "b2" {
  controls       = [fr.b2]
  responsibility = "Second mechanism of the closed cycle"
  decision       = "selected"
}

influence {
  from      = [dp.b1]
  to        = fr.b1
  effect    = "material"
  mechanism = "Diagonal b1"
}

influence {
  from      = [dp.b2]
  to        = fr.b2
  effect    = "material"
  mechanism = "Diagonal b2"
}

influence {
  from      = [dp.b1]
  to        = fr.b2
  effect    = "material"
  mechanism = "The first mechanism feeds the second requirement"
}

influence {
  from      = [dp.b2]
  to        = fr.b1
  effect    = "material"
  mechanism = "The second mechanism feeds the first requirement"
}

fr "c1" {
  parent    = dp.c
  statement = "First requirement with a cross effect"
}

fr "c2" {
  parent    = dp.c
  statement = "Second requirement with a cross effect"
}

dp "c1" {
  controls       = [fr.c1]
  responsibility = "First mechanism with a cross effect"
  decision       = "selected"
}

dp "c2" {
  controls       = [fr.c2]
  responsibility = "Second mechanism with a cross effect"
  decision       = "selected"
}

influence {
  from      = [dp.c1]
  to        = fr.c1
  effect    = "material"
  mechanism = "Diagonal c1"
}

influence {
  from      = [dp.c2]
  to        = fr.c2
  effect    = "material"
  mechanism = "Diagonal c2"
}

influence {
  from      = [dp.c1]
  to        = fr.c2
  effect    = "material"
  mechanism = "The first mechanism feeds the second requirement"
}

fr "d1" {
  parent    = dp.d
  statement = "Requirement whose control has no effect"
}

dp "d1" {
  controls       = [fr.d1]
  responsibility = "Mechanism with no effect on its requirement"
  decision       = "selected"
}

influence {
  from    = [dp.d1]
  to      = fr.d1
  effect  = "none"
  because = "The mechanism does not change the requirement"
}
