package main

func createProduct(product *Product) error {
	_, err := db.Exec(
		`INSERT INTO public.products (name, price, description, category_id)
		 VALUES ($1, $2, $3, $4);`,
		product.Name, product.Price, product.Description, product.CategoryId,
	)
	return err
}

func getProduct(id int) (Product, error) {
	var p Product
	row := db.QueryRow("SELECT * FROM products WHERE id=$1;", id)

	err := row.Scan(&p.ID, &p.Name, &p.Price, &p.Description, &p.CategoryId)

	if err != nil {
		return Product{}, err
	}
	return p, nil
}

func getAllProduct() ([]Product, error) {
	rows, err := db.Query("SELECT * FROM products ORDER BY id ASC")

	if err != nil {
		return nil, err
	}

	var products []Product
	for rows.Next() {
		var p Product
		err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Description, &p.CategoryId)
		if err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return products, nil
}

func updateProduct(id int, product *Product) (Product, error) {
	var p Product
	row := db.QueryRow("UPDATE public.products SET name=$1, price=$2, description=$3, category_id=$4 WHERE id=$5 RETURNING id, name, price, description, category_id;", product.Name, product.Price, product.Description, product.CategoryId, id)
	err := row.Scan(&p.ID, &p.Name, &p.Price, &p.Description, &p.CategoryId)
	if err != nil {
		return Product{}, err
	}
	return p, err
}

func deleteProduct(id int) error {
	_, err := db.Exec("DELETE FROM products WHERE id=$1;", id)
	return err
}