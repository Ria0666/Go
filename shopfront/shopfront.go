//go:build !solution

package shopfront

import (
	"context"
	"strconv"

	"github.com/go-redis/redis/v8"
)

type counterStore struct {
	cli *redis.Client
}

func New(redisClient *redis.Client) Counters {
	return &counterStore{cli: redisClient}
}

func (c *counterStore) RecordView(ctx context.Context, itemID ItemID, userID UserID) error {
	pipe := c.cli.Pipeline()

	viewsKey := viewsKey(itemID)
	itemKey := itemUsersKey(itemID)
	userKey := userKey(userID)

	pipe.Incr(ctx, viewsKey)
	pipe.SAdd(ctx, itemKey, userKey)

	_, err := pipe.Exec(ctx)
	return err
}

func (c *counterStore) GetItems(ctx context.Context, itemIDs []ItemID, userID UserID) ([]Item, error) {
	if len(itemIDs) == 0 {
		return nil, nil
	}

	pipe := c.cli.Pipeline()
	viewCmds := make([]*redis.StringCmd, len(itemIDs))
	seenCmds := make([]*redis.BoolCmd, len(itemIDs))

	uKey := userKey(userID)

	for i, id := range itemIDs {
		viewCmds[i] = pipe.Get(ctx, viewsKey(id))
		seenCmds[i] = pipe.SIsMember(ctx, itemUsersKey(id), uKey)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, err
	}

	items := make([]Item, len(itemIDs))

	for i := range itemIDs {
		count, err := viewCmds[i].Int()
		if err != nil && err != redis.Nil {
			return nil, err
		}
		viewed, err := seenCmds[i].Result()
		if err != nil && err != redis.Nil {
			return nil, err
		}
		items[i] = Item{
			ViewCount: count,
			Viewed:    viewed,
		}
	}

	return items, nil
}

func itemUsersKey(id ItemID) string {
	return "sf:item:" + strconv.FormatInt(int64(id), 10) + ":users"
}

func viewsKey(id ItemID) string {
	return "sf:item:" + strconv.FormatInt(int64(id), 10) + ":views"
}

func userKey(id UserID) string {
	return strconv.FormatInt(int64(id), 10)
}
