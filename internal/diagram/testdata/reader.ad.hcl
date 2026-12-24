# Every block type of the language, and a scenario that applies in one context only.
design "reader" {
  boundary = "A small shop that takes and ships orders."
}

source "plan" {
  title = "Shop plan"
}

stakeholder "buyer" {
  role = "A person who orders goods."
}

need "quick_order" {
  statement   = "Buyers place an order quickly."
  why         = "Slow orders are left unfinished."
  stakeholder = stakeholder.buyer
}

constraint "one_region" {
  statement = "Data stays in one region."
}

assumption "stable_prices" {
  statement = "Prices do not change during an order."
  status    = "to_validate"
}

workload "season" {
  description = "Orders of a sale."
}

context "busy" {
  description = "The shop during a sale."
  workload    = workload.season
  assumes     = [assumption.stable_prices]
}

state "basket" {
  description = "The goods that a buyer chose."
}

fr "take_order" {
  alias      = "FR1"
  need       = [need.quick_order]
  statement  = "Take an order."
  bounded_by = [constraint.one_region]

  criterion "fast" {
    metric = "order_seconds"
    op     = "<="
    value  = 2
    unit   = "s"
  }
}

fr "ship_order" {
  alias     = "FR2"
  need      = [need.quick_order]
  statement = "Ship an order."

  criterion "complete" {
    statement = "Every good of the order is in the parcel."
  }
}

dp "order_form" {
  alias          = "DP1"
  controls       = [fr.take_order]
  responsibility = "Collect the goods and the address."
  decision       = "selected"
  why            = "One page is enough."
  owns_state     = [state.basket]
  holds_if       = [assumption.stable_prices]
}

dp "packing_list" {
  alias          = "DP2"
  controls       = [fr.ship_order]
  responsibility = "List the goods to pack."
  decision       = "selected"
  reads_state    = [state.basket]
}

dp "phone_order" {
  controls       = [fr.take_order]
  responsibility = "Take orders by phone."
  decision       = "rejected"
}

influence {
  from      = [dp.order_form]
  to        = fr.take_order
  effect    = "material"
  mechanism = "The form decides how long an order takes."
}

influence {
  from      = [dp.order_form]
  to        = fr.ship_order
  effect    = "material"
  mechanism = "The form decides which goods are known."
}

influence {
  from      = [dp.packing_list]
  to        = fr.ship_order
  effect    = "material"
  mechanism = "The list decides what is packed."
}

influence {
  from    = [dp.packing_list]
  to      = fr.take_order
  effect  = "none"
  because = "The list is written after the order."
}

pv "form_page" {
  realizes = [dp.order_form]
  kind     = "file"
  address  = "web/order.html"
}

module "web" {
  realizes = [dp.order_form]
}

module "depot" {
  realizes     = [dp.packing_list]
  dependencies = [module.web]
}

flow "order" {
  owner = module.web
  steps = [dp.order_form, dp.packing_list]
}

decision "order_channel" {
  addresses = [fr.take_order]
  selected  = "form"
  why       = "Buyers are online already."

  candidate "form" {
    dps = [dp.order_form]
  }

  candidate "phone" {
    dps = [dp.phone_order]
  }
}

scenario "order_in_a_sale" {
  kind        = "operational"
  under       = context.busy
  description = "Take one order while many buyers are active."
  verifies    = [fr.take_order.criterion.fast]
  steps       = ["Send an order.", "Read the time."]
}

expect "forward" {
  scope          = design.reader
  order          = [dp.order_form, dp.packing_list]
  classification = "decoupled"
}

# The packing list has smaller parts, so the effect of the form on shipping is written on a
# larger requirement only.
fr "list_goods" {
  alias     = "FR2.1"
  parent    = dp.packing_list
  statement = "List the goods of an order."
}

fr "mark_packed" {
  alias     = "FR2.2"
  parent    = dp.packing_list
  statement = "Mark the goods that are packed."
}

dp "goods_table" {
  alias          = "DP2.1"
  controls       = [fr.list_goods]
  responsibility = "Hold one line for each good."
  decision       = "selected"
}

dp "packed_mark" {
  alias          = "DP2.2"
  controls       = [fr.mark_packed]
  responsibility = "Mark a line."
  decision       = "selected"
}

influence {
  from      = [dp.goods_table]
  to        = fr.list_goods
  effect    = "material"
  mechanism = "The table is the list."
}

influence {
  from      = [dp.goods_table]
  to        = fr.mark_packed
  effect    = "material"
  mechanism = "A mark needs a line."
}

influence {
  from      = [dp.packed_mark]
  to        = fr.mark_packed
  effect    = "material"
  mechanism = "The mark shows what is packed."
}

cells "packing" {
  scope    = dp.packing_list
  unlisted = "none"
  because  = "The other pairs of this level share nothing."
}
