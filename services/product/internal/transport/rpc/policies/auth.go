package policies

import (
	"github.com/ritchieridanko/apotekly/services/shared/constants"
	"github.com/ritchieridanko/apotekly/services/shared/libs/authorizer"
)

var Auth map[string]*authorizer.Authorizer = map[string]*authorizer.Authorizer{
	// Product
	"/product.v1.ProductService/CreateProduct": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RolePharmacy,
	),
	"/product.v1.ProductService/UpdateProduct": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RolePharmacy,
	),
	"/product.v1.ProductService/DeleteProduct": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RolePharmacy,
	),

	// Product Image
	"/product.v1.ProductImageService/UploadProductImages": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RolePharmacy,
	),
	"/product.v1.ProductImageService/UpdateProductImage": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RolePharmacy,
	),
	"/product.v1.ProductImageService/ReorderProductImage": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RolePharmacy,
	),
	"/product.v1.ProductImageService/DeleteProductImage": authorizer.NewAuthorizer(
		authorizer.AuthRequired,
		true,
		constants.RolePharmacy,
	),
}
