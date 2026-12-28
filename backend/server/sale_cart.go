package server

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"
)

func cashierOnly(action catalogAction) catalogAction {
	return func(r *catalogRequest) (any, error) {
		if r.user.Role != "CASHIER" {
			return nil, &problem{403, "FORBIDDEN", "Operasi khusus Kasir."}
		}
		return action(r)
	}
}

func cashierOrManager(action catalogAction) catalogAction {
	return func(r *catalogRequest) (any, error) {
		if r.user.Role != "CASHIER" && r.user.Role != "MANAGER" {
			return nil, &problem{403, "FORBIDDEN", "Operasi khusus Kasir atau Pengelola."}
		}
		return action(r)
	}
}

type saleConflict struct {
	cause   *problem
	context fields
}

func (e *saleConflict) Error() string { return e.cause.Error() }
func (e *saleConflict) Unwrap() error { return e.cause }
func conflict(code, detail string, context fields) error {
	return &saleConflict{&problem{409, code, detail}, context}
}

type cartItem struct {
	Kind        string       `json:"kind"`
	Product     string       `json:"product_id"`
	Unit        *string      `json:"sale_unit_id,omitempty"`
	Quantity    *string      `json:"quantity,omitempty"`
	Price       *string      `json:"expected_unit_price_idr,omitempty"`
	Factor      *string      `json:"expected_stock_factor,omitempty"`
	Base        *string      `json:"expected_stock_unit,omitempty"`
	Label       *string      `json:"unit_label,omitempty"`
	ThreadPrice *string      `json:"unit_price_idr,omitempty"`
	Subtotal    *string      `json:"subtotal_idr,omitempty"`
	WeighedKg   *string      `json:"weighed_kg,omitempty"`
	Colors      []colorInput `json:"colors,omitempty"`
	Existing    *string      `json:"existing_line_id,omitempty"`
}

type colorInput struct {
	Item   string  `json:"stock_item_id"`
	Weight string  `json:"weight"`
	Factor *string `json:"stock_factor,omitempty"`
	Base   *string `json:"expected_stock_unit,omitempty"`
}
type saleStockLine struct {
	Item     string  `json:"stock_item_id"`
	Color    *string `json:"color_name"`
	Quantity string  `json:"sale_quantity"`
	Factor   string  `json:"stock_factor"`
	Required string  `json:"stock_quantity"`
	Base     string  `json:"base_unit"`
}
type saleLine struct {
	No          int             `json:"line_no"`
	Kind        string          `json:"kind"`
	PricingMode string          `json:"pricing_mode,omitempty"`
	Product     string          `json:"product_id"`
	Name        string          `json:"product_name"`
	Unit        *string         `json:"sale_unit_id"`
	Label       string          `json:"unit_label"`
	Quantity    string          `json:"quantity"`
	Price       string          `json:"unit_price_idr"`
	WeighedKg   *string         `json:"weighed_kg,omitempty"`
	Subtotal    string          `json:"subtotal_idr"`
	Stock       []saleStockLine `json:"stock_lines"`
}
type requirement struct {
	Item      string `json:"stock_item_id"`
	Required  string `json:"required"`
	Available string `json:"available"`
	Base      string `json:"base_unit"`
}
type cart struct {
	Total     string        `json:"total_idr"`
	Lines     []saleLine    `json:"items"`
	Needs     []requirement `json:"stock_requirements"`
	shortages []requirement
}

func validLabel(label *string) bool {
	return label != nil && strings.TrimSpace(*label) != "" && !strings.ContainsRune(*label, 0) && utf8.RuneCountInString(*label) <= 80
}
func normalizePositive(n *string) bool {
	if n == nil {
		return false
	}
	s, ok := decimal(*n, true)
	if ok {
		*n = s
	}
	return ok
}
func validateThread(item *cartItem, save bool) error {
	if item.Unit != nil || item.Quantity != nil || item.Price != nil || item.Factor != nil || item.Base != nil {
		return invalid
	}
	if !validLabel(item.Label) || len(item.Colors) == 0 {
		return invalid
	}
	if item.Subtotal != nil {
		sub, err := strconv.ParseUint(strings.TrimSpace(*item.Subtotal), 10, 64)
		if err != nil || sub == 0 || sub > 999999999999999 {
			return invalid
		}
		s := strconv.FormatUint(sub, 10)
		item.Subtotal = &s
		if item.ThreadPrice == nil {
			if sub >= 1000000000000 {
				return invalid
			}
			item.ThreadPrice = &s
		} else if !normalizePositive(item.ThreadPrice) {
			return invalid
		}
	} else if !normalizePositive(item.ThreadPrice) {
		return invalid
	}
	if item.WeighedKg != nil && !normalizePositive(item.WeighedKg) {
		return invalid
	}
	seen := map[string]bool{}
	for i := range item.Colors {
		color := &item.Colors[i]
		if !positiveID(color.Item) || seen[color.Item] || !normalizePositive(&color.Weight) {
			return invalid
		}
		if color.Factor != nil && !normalizePositive(color.Factor) {
			return invalid
		}
		if (save || color.Base != nil) && !validLabel(color.Base) {
			return invalid
		}
		seen[color.Item] = true
	}
	return nil
}
func validateItems(items []cartItem, save bool) error {
	if len(items) == 0 {
		return invalid
	}
	for i := range items {
		item := &items[i]
		if !positiveID(item.Product) {
			return invalid
		}
		if item.Kind == "THREAD" {
			if err := validateThread(item, save); err != nil {
				return err
			}
			continue
		}
		if item.Kind != "REGULAR" || item.Unit == nil || !positiveID(*item.Unit) || !normalizePositive(item.Quantity) ||
			item.Label != nil || item.ThreadPrice != nil || item.Subtotal != nil || item.WeighedKg != nil || item.Colors != nil {
			return invalid
		}
		if save && (item.Price == nil || item.Base == nil || item.Factor == nil) {
			return invalid
		}
		for _, expect := range []*string{item.Price, item.Factor} {
			if expect != nil && !normalizePositive(expect) {
				return invalid
			}
		}
		if item.Base != nil && !validLabel(item.Base) {
			return invalid
		}
	}
	return nil
}

func verifyLine(index int, item cartItem, line saleLine, stock saleStockLine) error {
	var code string
	switch {
	case item.Base != nil && *item.Base != stock.Base:
		code = "STOCK_UNIT_CHANGED"
	case item.Factor != nil && *item.Factor != stock.Factor:
		code = "STOCK_FACTOR_CHANGED"
	case item.Price != nil && *item.Price != line.Price:
		code = "PRICE_CHANGED"
	default:
		return nil
	}
	return conflict(code, "Konfigurasi produk berubah. Periksa kembali pratinjau.", fields{"line_index": index,
		"current_unit_price_idr": line.Price, "current_stock_factor": stock.Factor, "current_stock_unit": stock.Base, "current_stock_quantity": stock.Required})
}

// Catalog writers lock the parent product first. Hold shared parent locks
// through commit, then acquire all balances in ascending numeric ID order.
func lockCart(r *catalogRequest, items []cartItem) error {
	ids := make([]int64, len(items))
	var colors []int64
	for i, item := range items {
		ids[i], _ = strconv.ParseInt(item.Product, 10, 64)
		for _, color := range item.Colors {
			id, _ := strconv.ParseInt(color.Item, 10, 64)
			colors = append(colors, id)
		}
	}
	ctx := r.Context()
	if _, err := r.tx.Exec(ctx, `SELECT id FROM pos.products WHERE id=ANY($1) ORDER BY id FOR SHARE`, ids); err != nil {
		return err
	}
	_, err := r.tx.Exec(ctx, `SELECT b.stock_item_id FROM pos.stock_balances b JOIN pos.stock_items i ON i.id=b.stock_item_id
		WHERE i.product_id=ANY($1) AND (i.product_kind='REGULAR' OR i.id=ANY($2))
		ORDER BY b.stock_item_id FOR UPDATE OF b`, ids, colors)
	return err
}

// Both preview and commit read one catalog snapshot. On commit this statement
// starts after the locks have been obtained, so availability is current.
func calculateCart(r *catalogRequest, items []cartItem) (cart, error) {
	var c cart
	seenLines := map[string]bool{}
	for _, item := range items {
		if id := item.Existing; id != nil {
			if r.PathValue("sale") == "" || item.Kind != "REGULAR" || !positiveID(*id) || seenLines[*id] {
				return c, invalid
			}
			seenLines[*id] = true
		}
	}
	payload, err := json.Marshal(items)
	if err != nil {
		return c, err
	}
	rows, err := r.tx.Query(r.Context(), `WITH inputs AS (
		SELECT n,v,p.id AS product,p.name,p.kind,p.pricing_mode
		FROM jsonb_array_elements($1::jsonb) WITH ORDINALITY AS input(v,n)
		JOIN pos.products p ON p.id=(v->>'product_id')::bigint AND p.kind=v->>'kind' AND p.is_active AND p.archived_at IS NULL
	), parts AS (
		SELECT n,1 AS part,product,name,kind,pricing_mode,u.id AS unit,u.label,u.price,u.stock_factor,i.id AS item,i.base_unit,i.color_name,true AS owned,
			(v->>'quantity')::numeric AS weight, NULL::pos.idr AS manual_subtotal, NULL::pos.qty AS weighed_kg
		FROM inputs JOIN pos.product_sale_units u ON u.id=(v->>'sale_unit_id')::bigint AND u.product_id=product AND u.is_active
		JOIN pos.stock_items i ON i.product_id=product AND i.is_active WHERE kind='REGULAR' AND NOT (v ? 'existing_line_id')
		UNION ALL
		SELECT n,1,s.product_id,s.product_name,s.product_kind,'FIXED',s.sale_unit_id,s.sale_unit_label,s.unit_price,
			l.stock_factor,l.stock_item_id,l.base_unit,l.color_name,true,(v->>'quantity')::numeric, NULL::pos.idr, NULL::pos.qty
		FROM jsonb_array_elements($1::jsonb) WITH ORDINALITY AS input(v,n)
		JOIN pos.sale_items s ON s.id=(v->>'existing_line_id')::bigint AND s.sale_id=nullif($2::text,'')::bigint
			AND s.product_id=(v->>'product_id')::bigint AND s.sale_unit_id=(v->>'sale_unit_id')::bigint
		JOIN pos.sale_item_stock_lines l ON l.sale_item_id=s.id
		UNION ALL
		SELECT n,part,product,name,kind,pricing_mode,NULL,btrim(v->>'unit_label'),(v->>'unit_price_idr')::numeric,
			coalesce((color->>'stock_factor')::numeric,1),i.id,i.base_unit,i.color_name,i.product_id=product,(color->>'weight')::numeric,
			nullif(v->>'subtotal_idr','')::pos.idr, nullif(v->>'weighed_kg','')::pos.qty
		FROM inputs CROSS JOIN LATERAL jsonb_array_elements(v->'colors') WITH ORDINALITY AS colors(color,part)
		JOIN pos.stock_items i ON i.id=(color->>'stock_item_id')::bigint AND i.is_active
		WHERE kind='THREAD'
	), amounts AS (
		SELECT n,sum(weight)::pos.qty AS quantity,
			coalesce(max(manual_subtotal), round(sum(weight)*price)::pos.idr) AS subtotal
		FROM parts GROUP BY n,price
	), lines AS (
		SELECT *, (sum(subtotal) OVER ())::pos.idr AS total FROM amounts
	), needs AS (
		SELECT *, (weight*stock_factor)::pos.qty AS needed FROM parts
	)
	SELECT n,part,kind,pricing_mode,product::text,name,unit::text,label,trim_scale(price)::text,trim_scale(weighed_kg)::text,trim_scale(lines.quantity)::text,subtotal::text,
		item::text,base_unit,color_name,weight::text,trim_scale(stock_factor)::text,trim_scale(needed)::text,
		total::text,trim_scale(required)::text,b.quantity::text,required>b.quantity,owned
	FROM (SELECT *, (sum(needed) OVER (PARTITION BY item))::pos.qty AS required FROM needs) stock
	JOIN lines USING(n) JOIN pos.stock_balances b ON b.stock_item_id=item ORDER BY n,part`, payload, r.PathValue("sale"))
	if err != nil {
		return c, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		var line saleLine
		var part int
		var stock saleStockLine
		var need requirement
		var short, owned bool
		err := rows.Scan(&line.No, &part, &line.Kind, &line.PricingMode, &line.Product, &line.Name, &line.Unit, &line.Label, &line.Price, &line.WeighedKg, &line.Quantity, &line.Subtotal,
			&stock.Item, &stock.Base, &stock.Color, &stock.Quantity, &stock.Factor, &stock.Required, &c.Total, &need.Required, &need.Available, &short, &owned)
		if err != nil {
			return c, err
		}
		if !owned {
			return c, invalid
		}
		if line.No > len(c.Lines)+1 {
			if items[len(c.Lines)].Existing != nil {
				return c, invalid
			}
			return c, notFound
		}
		index := line.No - 1
		if index == len(c.Lines) {
			c.Lines = append(c.Lines, line)
		}
		if part != len(c.Lines[index].Stock)+1 {
			return c, notFound
		}
		item := items[index]
		if line.Kind == "THREAD" {
			if line.PricingMode == "MANUAL" && item.WeighedKg != nil {
				return c, invalid
			}
			if line.PricingMode == "WEIGHED" && item.WeighedKg != nil && item.Subtotal == nil {
				return c, invalid
			}
			color := item.Colors[part-1]
			if color.Base != nil && *color.Base != stock.Base {
				return c, conflict("STOCK_UNIT_CHANGED", "Satuan stok warna berubah.", fields{"line_index": index, "stock_item_id": stock.Item, "current_stock_unit": stock.Base})
			}
			same := strings.ToLower(strings.TrimSpace(line.Label)) == strings.ToLower(strings.TrimSpace(stock.Base))
			if same && stock.Factor != "1" || !same && color.Factor == nil {
				return c, invalid
			}
		} else if err := verifyLine(index, item, line, stock); err != nil {
			return c, err
		}
		c.Lines[index].Stock = append(c.Lines[index].Stock, stock)
		if !seen[stock.Item] {
			need.Item, need.Base = stock.Item, stock.Base
			c.Needs = append(c.Needs, need)
			if short {
				c.shortages = append(c.shortages, need)
			}
			seen[stock.Item] = true
		}
	}
	if err := rows.Err(); err != nil {
		return c, err
	}
	if len(c.Lines) != len(items) {
		if items[len(c.Lines)].Existing != nil {
			return c, invalid
		}
		return c, notFound
	}
	for i, item := range items {
		if item.Kind == "THREAD" && len(item.Colors) != len(c.Lines[i].Stock) {
			return c, notFound
		}
	}
	return c, nil
}
func previewSale(r *catalogRequest) (any, error) {
	var in struct {
		Items    []cartItem `json:"items"`
		Sale     *string    `json:"sale_id"`
		Revision *int       `json:"revision"`
	}
	if err := decode(r.w, r.Request, &in); err != nil {
		return nil, err
	}
	if in.Sale != nil || in.Revision != nil {
		if in.Sale == nil || !positiveID(*in.Sale) || in.Revision == nil {
			return nil, invalid
		}
		r.SetPathValue("sale", *in.Sale)
		s, err := getSale(r, false)
		if err != nil {
			return nil, err
		}
		if err := canChange(s, *in.Revision, "PENDING_CONFIRMATION"); err != nil {
			return nil, err
		}
	}
	if err := validateItems(in.Items, false); err != nil {
		return nil, err
	}
	return calculateCart(r, in.Items)
}
