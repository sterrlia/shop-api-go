package repository

import (
	sq "github.com/Masterminds/squirrel"
	"github.com/jmoiron/sqlx"
	"github.com/sterrlia/shop-api-go/internal/product/domain"
	"github.com/sterrlia/shop-api-go/pkg/typing"
)

type ProductPriceRepository struct {
	DB *sqlx.DB
}

func (ths *ProductPriceRepository) UpdateProductPrice(
	tx *sqlx.Tx,
	price domain.ProductPrice,
) error {
	sqlQuery := `
		insert into product_price (product_id, region_id, purchase_price, sell_price, discounted_price)
		values (:product_id, :region_id, :purchase_price, :sell_price, :discounted_price)
			on conflict (product_id, region_id)
			do update set
				purchase_price = EXCLUDED.purchase_price,
				sell_price = EXCLUDED.sell_price,
				discounted_price = EXCLUDED.discounted_price
	`

	params := map[string]any{
		"product_id":       price.ProductId,
		"region_id":        price.RegionId,
		"purchase_price":   price.PurchasePrice,
		"sell_price":       price.SellPrice,
		"discounted_price": price.DiscountedPrice,
	}

	var executor sqlx.Ext
	if tx != nil {
		executor = tx
	} else {
		executor = ths.DB
	}

	_, err := sqlx.NamedExec(executor, sqlQuery, params)
	return err
}

type ProductRepository struct {
	DB *sqlx.DB
}

func (ths *ProductRepository) FindInvalidIds(ids []domain.ProductId) ([]domain.ProductId, error) {
	intIds := typing.IdsToInts(ids)
	invalidIntIds, error := findInvalidIds(ths.DB, "product", intIds)
	invalidIds := typing.IntsToIds[domain.ProductId](invalidIntIds)

	return invalidIds, error
}

type RegionRepository struct {
	DB *sqlx.DB
}

func (ths *RegionRepository) FindInvalidIds(ids []domain.RegionId) ([]domain.RegionId, error) {
	intIds := typing.IdsToInts(ids)
	invalidIntIds, error := findInvalidIds(ths.DB, "product", intIds)
	invalidIds := typing.IntsToIds[domain.RegionId](invalidIntIds)

	return invalidIds, error
}

func findInvalidIds(db *sqlx.DB, tableName string, ids []int) ([]int, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	query, args, err := sq.Select("id").
		From(tableName).
		Where(sq.NotEq{"id": ids}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}

	invalidIDs := make([]int, 0)
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		invalidIDs = append(invalidIDs, id)
	}

	return invalidIDs, nil
}
