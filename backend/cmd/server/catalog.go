package main

import "net/http"

const productJSON = `jsonb_build_object('id',p.id::text,'name',p.name,'kind',p.kind,'is_active',p.is_active)`
const unitJSON = `jsonb_build_object('id',u.id::text,'product_id',u.product_id::text,'label',u.label,
	'price_idr',u.price::text,'stock_factor',u.stock_factor::text,'is_active',u.is_active)`
const itemJSON = `jsonb_build_object('id',i.id::text,'product_id',i.product_id::text,'color_name',i.color_name,
	'base_unit',i.base_unit,'quantity',b.quantity::text,'is_active',i.is_active)`
const itemJoin = ` FROM pos.stock_items i JOIN pos.stock_balances b ON b.stock_item_id=i.id `

func productDetail(r *catalogRequest) (any, error) {
	return r.jsonRow(`SELECT `+productJSON+` || jsonb_build_object(
		'sale_units',COALESCE((SELECT jsonb_agg(`+unitJSON+` ORDER BY u.id)
			FROM pos.product_sale_units u WHERE u.product_id=p.id AND ($2 OR u.is_active)),'[]'),
		'stock_items',COALESCE((SELECT jsonb_agg(`+itemJSON+` ORDER BY i.id)`+itemJoin+`
			WHERE i.product_id=p.id AND ($2 OR i.is_active)),'[]'))
		FROM pos.products p WHERE p.id=$1 AND ($2 OR p.is_active)`, r.PathValue("product"), r.user.Role == "MANAGER")
}

// Serialize parent and child edits before rechecking the complete configuration.
func lockProduct(r *catalogRequest) (string, error) {
	var kind string
	err := r.tx.QueryRow(r.Context(), `SELECT kind FROM pos.products WHERE id=$1 FOR UPDATE`, r.PathValue("product")).Scan(&kind)
	return kind, err
}
func checkProduct(r *catalogRequest) error {
	var valid bool
	err := r.tx.QueryRow(r.Context(), `SELECT
		(NOT p.is_active OR (EXISTS(SELECT FROM pos.stock_items WHERE product_id=p.id AND is_active)
		AND (p.kind='THREAD' OR EXISTS(SELECT FROM pos.product_sale_units WHERE product_id=p.id AND is_active))))
		AND NOT EXISTS (SELECT FROM pos.product_sale_units u JOIN pos.stock_items i USING(product_id)
			WHERE u.product_id=p.id AND u.label_key=lower(btrim(i.base_unit)) AND u.stock_factor<>1)
		FROM pos.products p WHERE p.id=$1`, r.PathValue("product")).Scan(&valid)
	if err != nil {
		return err
	}
	if !valid {
		return catalogConflict
	}
	return nil
}
func saveProduct(r *catalogRequest) (any, error) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		f, err := input(r.w, r.Request, "name kind", "")
		if err != nil {
			return nil, err
		}
		var id string
		err = r.tx.QueryRow(ctx, `INSERT INTO pos.products(name,kind) VALUES($1,$2) RETURNING id::text`, f.value("name"), f.value("kind")).Scan(&id)
		if err != nil {
			return nil, err
		}
		r.SetPathValue("product", id)
	} else {
		f, err := input(r.w, r.Request, "", "name is_active")
		if err != nil {
			return nil, err
		}
		if _, err := lockProduct(r); err != nil {
			return nil, err
		}
		_, err = r.tx.Exec(ctx, `UPDATE pos.products SET name=COALESCE($2,name),is_active=COALESCE($3,is_active),updated_at=now() WHERE id=$1`, r.PathValue("product"), f.value("name"), f.value("is_active"))
		if err != nil {
			return nil, err
		}
		if err := checkProduct(r); err != nil {
			return nil, err
		}
	}
	return productDetail(r)
}
func saveUnit(r *catalogRequest) (any, error) {
	ctx := r.Context()
	create := r.Method == http.MethodPost
	required, optional := "", "label price_idr stock_factor is_active"
	if create {
		required, optional = "label price_idr stock_factor", ""
	}
	f, err := input(r.w, r.Request, required, optional)
	if err != nil {
		return nil, err
	}
	kind, err := lockProduct(r)
	if err != nil {
		return nil, err
	}
	if kind != "REGULAR" {
		return nil, catalogConflict
	}
	product, id := r.PathValue("product"), r.PathValue("unit")
	if create {
		var hasStock bool
		err = r.tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM pos.stock_items WHERE product_id=$1)`, product).Scan(&hasStock)
		if err != nil {
			return nil, err
		}
		if !hasStock {
			return nil, catalogConflict
		}
		err = r.tx.QueryRow(ctx, `INSERT INTO pos.product_sale_units(product_id,label,price,stock_factor)
			VALUES($1,$2,$3::text::numeric,$4::text::numeric) RETURNING id::text`, product, f.value("label"), f.value("price_idr"), f.value("stock_factor")).Scan(&id)
	} else {
		err = r.tx.QueryRow(ctx, `UPDATE pos.product_sale_units SET label=COALESCE($3::text,label),
			price=COALESCE($4::text::numeric,price),stock_factor=COALESCE($5::text::numeric,stock_factor),
			is_active=COALESCE($6,is_active),updated_at=now() WHERE product_id=$1 AND id=$2 RETURNING id::text`,
			product, id, f.value("label"), f.value("price_idr"), f.value("stock_factor"), f.value("is_active")).Scan(&id)
	}
	if err != nil {
		return nil, err
	}
	if err := checkProduct(r); err != nil {
		return nil, err
	}
	return r.jsonRow(`SELECT `+unitJSON+` FROM pos.product_sale_units u WHERE id=$1`, id)
}
func saveItem(r *catalogRequest) (any, error) {
	ctx := r.Context()
	create := r.Method == http.MethodPost
	required, optional := "", "base_unit color_name is_active"
	if create {
		required, optional = "base_unit", "color_name"
	}
	f, err := input(r.w, r.Request, required, optional)
	if err != nil {
		return nil, err
	}
	kind, err := lockProduct(r)
	if err != nil {
		return nil, err
	}
	if (kind == "REGULAR" && f["color_name"] != nil) || (kind == "THREAD" && create && f["color_name"] == nil) {
		return nil, invalid
	}
	product, id := r.PathValue("product"), r.PathValue("item")
	if create {
		err = r.tx.QueryRow(ctx, `INSERT INTO pos.stock_items(product_id,product_kind,base_unit,color_name) VALUES($1,$2,$3,$4) RETURNING id::text`, product, kind, f.value("base_unit"), f.value("color_name")).Scan(&id)
		if err != nil {
			return nil, err
		}
		_, err = r.tx.Exec(ctx, `INSERT INTO pos.stock_balances(stock_item_id) VALUES($1)`, id)
	} else {
		var base string
		err = r.tx.QueryRow(ctx, `SELECT i.base_unit`+itemJoin+`WHERE i.product_id=$1 AND i.id=$2 FOR UPDATE OF b`, product, id).Scan(&base)
		if err != nil {
			return nil, err
		}
		if unit := f.value("base_unit"); unit != nil && unit != base {
			// Check usage in a fresh snapshot after acquiring the balance lock.
			var used bool
			err = r.tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM pos.stock_movements WHERE stock_item_id=$1
				UNION ALL SELECT FROM pos.sale_item_stock_lines WHERE stock_item_id=$1)`, id).Scan(&used)
			if err != nil {
				return nil, err
			}
			if used {
				return nil, unitLocked
			}
		}
		_, err = r.tx.Exec(ctx, `UPDATE pos.stock_items SET base_unit=COALESCE($2::text,base_unit),color_name=COALESCE($3::text,color_name),
			is_active=COALESCE($4,is_active),updated_at=now() WHERE id=$1`, id, f.value("base_unit"), f.value("color_name"), f.value("is_active"))
	}
	if err != nil {
		return nil, err
	}
	if err := checkProduct(r); err != nil {
		return nil, err
	}
	return r.jsonRow(`SELECT `+itemJSON+itemJoin+` WHERE i.id=$1`, id)
}

func stockDetail(r *catalogRequest) (any, error) {
	return r.jsonRow(`SELECT `+itemJSON+` || jsonb_build_object('product_name',p.name,'stock_revision',b.revision::text,
		'opening_set',b.opening_set_at IS NOT NULL,'can_set_opening',b.revision=0)`+itemJoin+`
		JOIN pos.products p ON p.id=i.product_id WHERE i.id=$1`, r.PathValue("item"))
}
