package services

import (
	"time"

	"github.com/google/uuid"

	"movies-api-go/infrastructure/config"
	"movies-api-go/infrastructure/errors"
	"movies-api-go/infrastructure/types"
	"movies-api-go/infrastructure/utils"
	"movies-api-go/models/main_db/iam"
	"movies-api-go/modules/iam/auth/dtos/params"
	"movies-api-go/modules/iam/auth/dtos/results"
	"movies-api-go/modules/iam/auth/messages"
	authRepository "movies-api-go/modules/iam/auth/repositories"
	roleResults "movies-api-go/modules/iam/role/dtos/results"
	userResults "movies-api-go/modules/iam/user/dtos/results"
	userRepository "movies-api-go/modules/iam/user/repositoires"
)

func SignIn(dto *params.AuthSignInParam) *results.AuthSignInResult {
	user := userRepository.FindByEmail(dto.Email)

	if user == nil {
		panic(errors.BadRequest(messages.ErrAuthFailed))
	}

	isPasswordValid := utils.CheckPassword(dto.Password, user.Password)
	if !isPasswordValid {
		panic(errors.BadRequest(messages.ErrAuthFailed))
	}

	accessToken, accessTokenExpiredAt := generateAccessToken(user)
	refreshToken, refreshTokenExpiredAt := generateRefreshToken(user)

	return &results.AuthSignInResult{
		AccessToken: results.AuthTokenResult{
			Token:     accessToken,
			ExpiresAt: accessTokenExpiredAt,
		},
		RefreshToken: results.AuthTokenResult{
			Token:     refreshToken,
			ExpiresAt: refreshTokenExpiredAt,
		},
	}
}

func generateUserTokenPayload(user *iam.User) types.TUserPayload {
	userRoleIds := utils.Map(user.Roles, func(role iam.Role) uuid.UUID {
		return role.Id
	})
	userPayload := types.TUserPayload{
		Id:      user.Id,
		RoleIds: userRoleIds,
	}
	return userPayload
}

func generateAccessToken(user *iam.User) (string, time.Time) {
	userPayload := generateUserTokenPayload(user)
	accessTokenExpiredIn, err := time.ParseDuration(config.JWT_ACCESS_TOKEN_EXPIRES_IN)
	if err != nil {
		panic(err)
	}
	accessTokenExpiredAt := time.Now().Add(accessTokenExpiredIn)
	accessToken := utils.CreateToken(userPayload, config.JWT_ACCESS_TOKEN_SECRET, accessTokenExpiredAt.Unix())
	return accessToken, accessTokenExpiredAt
}

func generateRefreshToken(user *iam.User) (string, time.Time) {
	userPayload := generateUserTokenPayload(user)
	refreshTokenExpiredIn, err := time.ParseDuration(config.JWT_REFRESH_TOKEN_EXPIRES_IN)
	if err != nil {
		panic(err)
	}
	refreshTokenExpiredAt := time.Now().Add(refreshTokenExpiredIn)
	refreshToken := utils.CreateToken(userPayload, config.JWT_REFRESH_TOKEN_SECRET, refreshTokenExpiredAt.Unix())

	refreshTokenModel := iam.UserToken{
		UserId:    user.Id,
		Token:     refreshToken,
		ExpiresAt: refreshTokenExpiredAt,
	}
	authRepository.SaveUserToken(&refreshTokenModel)
	return refreshToken, refreshTokenExpiredAt
}

func Profile(accessToken string) *userResults.UserResult {
	payload := parsingToken(accessToken, config.JWT_ACCESS_TOKEN_SECRET)

	user := userRepository.FindById(payload.Id)
	if user == nil {
		panic(errors.NotFound(messages.ErrUserTokenNotFoundOrDeleted))
	}

	return &userResults.UserResult{
		Id:    user.Id,
		Name:  user.Name,
		Email: user.Email,
		Roles: utils.Map(user.Roles, func(role iam.Role) *roleResults.RoleResult {
			return &roleResults.RoleResult{
				Id:   role.Id,
				Name: role.Name,
				Key:  role.Key,
			}
		}),
	}
}

func parsingToken(token string, secret string) *types.TUserPayload {
	defer func() {
		if recover() != nil {
			panic(errors.Unauthorized(messages.ErrTokenExpired))
		}
	}()

	return utils.ParseToken[*types.TUserPayload](token, secret)
}

func RenewToken(refreshToken string) *results.AuthTokenResult {
	payload := parsingToken(refreshToken, config.JWT_REFRESH_TOKEN_SECRET)

	userToken := authRepository.GetUserToken(payload.Id, refreshToken)
	if userToken == nil {
		panic(errors.Unauthorized(messages.ErrTokenExpired))
	}

	user := userRepository.FindById(payload.Id)
	if user == nil {
		panic(errors.NotFound(messages.ErrUserTokenNotFoundOrDeleted))
	}

	accessToken, accessTokenExpiredAt := generateAccessToken(user)

	return &results.AuthTokenResult{
		Token:     accessToken,
		ExpiresAt: accessTokenExpiredAt,
	}
}

func Logout(refreshToken string) {
	payload := parsingToken(refreshToken, config.JWT_REFRESH_TOKEN_SECRET)

	userToken := authRepository.GetUserToken(payload.Id, refreshToken)
	if userToken == nil {
		panic(errors.Unauthorized(messages.ErrTokenExpired))
	}

	authRepository.DeleteUserToken(payload.Id, refreshToken)
}
