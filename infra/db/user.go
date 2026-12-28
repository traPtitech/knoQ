package db

import (
	"context"
	"errors"

	"github.com/gofrs/uuid"
	"github.com/samber/lo"
	"github.com/traPtitech/knoQ/domain"
	"gorm.io/gorm"
)

func userPreload(tx *gorm.DB) *gorm.DB {
	return tx.Preload("Provider")
}

// LoginUser のときのみ，プロバイダ，トークン情報が含まれる
func (repo *gormRepository) SaveUser(ctx context.Context, args domain.SaveUserArgs) (*domain.User, error) {
	user := User{
		ID:    args.UserID,
		State: args.State,
		Token: Token{
			UserID: args.UserID,
			Oauth2Token: &Oauth2Token{
				AccessToken:  args.AccessToken,
				TokenType:    args.TokenType,
				RefreshToken: args.RefreshToken,
				Expiry:       args.Expiry,
			},
		},
		Provider: Provider{
			UserID:  args.UserID,
			Issuer:  args.Issuer,
			Subject: args.Subject,
		},
	}
	u, err := saveUser(getTx(ctx, repo.db.WithContext(ctx)), &user)
	if err != nil {
		return nil, defaultErrorHandling(err)
	}
	du := convUserTodomainUser(*u)
	return &du, defaultErrorHandling(err)
}

func (repo *gormRepository) UpdateiCalSecret(ctx context.Context, userID uuid.UUID, secret string) error {
	err := updateiCalSecret(getTx(ctx, repo.db.WithContext(ctx)), userID, secret)
	return defaultErrorHandling(err)
}

func (repo *gormRepository) GetUser(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	u, err := getUser(userPreload(getTx(ctx, repo.db.WithContext(ctx))), userID)
	du := convUserTodomainUser(*u)
	return &du, defaultErrorHandling(err)
}

func (repo *gormRepository) GetAllUsers(ctx context.Context, onlyActive bool) ([]*domain.User, error) {
	us, err := getAllUsers(userPreload(getTx(ctx, repo.db.WithContext(ctx))), onlyActive)
	dus := lo.Map(us, func(u *User, _ int) *domain.User {
		return &domain.User{
			ID:         u.ID,
			Privileged: u.Privilege,
			State:      u.State,
			Provider: &domain.Provider{
				Issuer:  u.Provider.Issuer,
				Subject: u.Provider.Subject,
			},
		}
	})
	return dus, defaultErrorHandling(err)
}

func (repo *gormRepository) SyncUsers(ctx context.Context, args []domain.SyncUserArgs) error {
	tx := getTx(ctx, repo.db.WithContext(ctx))
	err := tx.Transaction(func(tx *gorm.DB) error {
		existingUsers, err := getAllUsers(tx, false)
		if err != nil {
			return err
		}

		for _, arg := range args {
			exist := false
			for _, eu := range existingUsers {
				if arg.UserID == eu.ID {
					// contains
					exist = true
					if arg.State != eu.State {
						eu.State = arg.State
						_, err := saveUser(tx, eu)
						if err != nil {
							return err
						}
					}
					break
				}
			}
			u := &User{
				ID:    arg.UserID,
				State: arg.State,
				Provider: Provider{
					UserID:  arg.UserID,
					Issuer:  arg.Issuer,
					Subject: arg.Subject,
				},
			}
			if !exist {
				_, err := saveUser(tx, u)
				if err != nil {
					return err
				}
			}
		}
		return nil
	})

	return defaultErrorHandling(err)
}

// saveUser user.IcalSecret == "" の時、値は更新されません。
// また、user.Provider, user.Tokenは空の時、更新されません。
// user.Privilegeは常に更新されません。
func saveUser(db *gorm.DB, user *User) (*User, error) {
	err := db.Transaction(func(tx *gorm.DB) error {
		existingUser, err := getUser(tx.Preload("Provider").Preload("Token"), user.ID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Userを新たに Create
			if user.ID == uuid.Nil {
				// IDを新たに作成する場合
				user.ID, err = uuid.NewV4()
				if err != nil {
					return err
				}
			}
			// 関連の作成
			err := tx.Create(user).Error
			if err != nil {
				return err
			}
			if user.Provider.UserID != uuid.Nil {
				err = tx.Save(user.Provider).Error
				if err != nil {
					return err
				}
			}
			if user.Token.Oauth2Token != nil {
				user.Token.UserID = user.ID
				if err := saveToken(tx, &user.Token); err != nil {
					return err
				}
			}
			return nil
		}
		if err != nil {
			return err
		}

		if user.IcalSecret == "" {
			user.IcalSecret = existingUser.IcalSecret
		}
		// 関連の更新
		err = tx.Updates(user.Provider).Error
		if err != nil {
			return err
		}
		if user.Token.Oauth2Token != nil {
			user.Token.UserID = user.ID
			if err := saveToken(tx, &user.Token); err != nil {
				return err
			}
		}
		return tx.Updates(user).Error
		// return tx.Session(&gorm.Session{FullSaveAssociations: true}).Updates(user).Error
	})

	return user, err
}

func updateiCalSecret(db *gorm.DB, userID uuid.UUID, secret string) error {
	return db.Model(&User{ID: userID}).Update("ical_secret", secret).Error
}

func getUser(db *gorm.DB, userID uuid.UUID) (*User, error) {
	user := User{}
	err := db.Take(&user, userID).Error
	return &user, err
}

func getAllUsers(db *gorm.DB, onlyActive bool) ([]*User, error) {
	users := make([]*User, 0)
	if onlyActive {
		err := db.Where("state = ?", 1).Find(&users).Error
		return users, err
	}
	err := db.Find(&users).Error
	return users, err
}

func (repo *gormRepository) GrantPrivilege(ctx context.Context, userID uuid.UUID) error {
	err := grantPrivilege(getTx(ctx, repo.db.WithContext(ctx)), userID)
	return defaultErrorHandling(err)
}

func (repo *gormRepository) RevokePrivilege(ctx context.Context, userID uuid.UUID) error {
	err := revokePrivilege(getTx(ctx, repo.db.WithContext(ctx)), userID)
	return defaultErrorHandling(err)
}

func grantPrivilege(db *gorm.DB, userID uuid.UUID) error {
	err := db.Model(&User{ID: userID}).Update("privilege", true).Error
	return err
}

func revokePrivilege(db *gorm.DB, userID uuid.UUID) error {
	err := db.Model(&User{ID: userID}).Update("privilege", false).Error
	return err
}

func (repo *gormRepository) GetICalSecret(ctx context.Context, userID uuid.UUID) (string, error) {
	u, err := getUser(getTx(ctx, repo.db.WithContext(ctx)), userID)
	if err != nil {
		return "", defaultErrorHandling(err)
	}

	return u.IcalSecret, nil
}
