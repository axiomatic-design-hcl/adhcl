design "support" {
  boundary = "A design with one premised influence and one bare influence"
}

need "served" {
  statement = "The outcome that the user needs"
}

assumption "premise" {
  statement = "The first mechanism keeps its behavior"
  status    = "assumed"
}

fr "x" {
  need      = [need.served]
  statement = "First requirement"
}

fr "y" {
  need      = [need.served]
  statement = "Second requirement"
}

dp "x" {
  controls       = [fr.x]
  responsibility = "First mechanism"
  decision       = "selected"
}

dp "y" {
  controls       = [fr.y]
  responsibility = "Second mechanism"
  decision       = "selected"
}

influence {
  from      = [dp.x]
  to        = fr.x
  effect    = "material"
  mechanism = "The first mechanism sets the first requirement"
  holds_if  = [assumption.premise]
}

influence {
  from      = [dp.y]
  to        = fr.y
  effect    = "material"
  mechanism = "The second mechanism sets the second requirement"
}

cells "others" {
  scope    = design.support
  unlisted = "none"
  because  = "The mechanisms are independent"
}
