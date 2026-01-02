package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html"
	"log"
	"os"
	"time"

	"github.com/AtwolfOG/gator/internal/config"
	"github.com/AtwolfOG/gator/internal/database"
	"github.com/AtwolfOG/gator/rssfeed"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
)
type state struct{
	db *database.Queries
	cfg *config.Config
}
type command struct{
	name string
	args []string
}
type commands struct{
	handlers map[string]func(*state, command) error
}
func (c *commands) run(s *state, cmd command) error{
	handler, ok := c.handlers[cmd.name]
	if !ok{
		return fmt.Errorf("invalid command")
	}
	err := handler(s, cmd)
	if err != nil{
		return err
	}
	return nil
}
func (c *commands) register(name string, f func(*state, command) error){
	c.handlers[name] = f
}

func handlerLogin(s *state, cmd command) error{
	if len(cmd.args) == 0 {
		return fmt.Errorf("provide a username")
	}
	if len(cmd.args) > 1{
		return fmt.Errorf("invalid length of args")
	}
	_, err := s.db.GetUser(context.Background(), cmd.args[0])
	if err != nil{
		os.Exit(1)
	}
	err = s.cfg.SetUser(cmd.args[0])
	if err != nil{
		return err
	}
	fmt.Println("The user has been set")
	return nil
}
func register(s *state, cmd command) error{
	if len(cmd.args) == 0 {
		return fmt.Errorf("provide a username")
	}
	if len(cmd.args) > 1{
		return fmt.Errorf("invalid length of args")
	}
	newUser := database.CreateUserParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Name: cmd.args[0]}
	user, err := s.db.CreateUser(context.Background(), newUser,)
	if err != nil{
		os.Exit(1)
	}
	err = s.cfg.SetUser(user.Name)
	if err != nil{
		return err
	}
	fmt.Println("User has been created")
	fmt.Println(user)
	return nil
}
func reset(s *state, cmd command) error{
	// if len(cmd.args) != 0{
	// 	return fmt.Errorf("no args needed")
	// }
	err := s.db.Reset(context.Background())
	if err != nil{
		os.Exit(1)
	}
	return nil
}
func users(s *state, cmd command) error{
	users, err := s.db.GetUsers(context.Background())
	if err != nil{
		os.Exit(1)
	}
	for _, user := range users{
		if user.Name == s.cfg.CurrentUserName{
			fmt.Println("*", user.Name, "(current)")
		}else{
			fmt.Println("*", user.Name)
		}
	}
	return nil
}
func agg(s *state, cmd command) error{
	if len(cmd.args) != 1{
		return errors.New("provide time argument")
	}
	duration, err := time.ParseDuration(cmd.args[0])
	if err != nil{
		return err
	}
	tick := time.NewTicker(duration)
	for ;;<- tick.C{
		scrapeFeeds(s)
	}
}
func addfeed(s *state, cmd command, user database.User) error{
	if len(cmd.args) != 2{
		return fmt.Errorf("only arguments name and url should be provided")
	}
	id := user.ID
	fmt.Println("user:", id)
	params := database.AddFeedParams{
		ID: uuid.New(),
		Name: cmd.args[0], 
		Url: cmd.args[1],
		UserID: id, 
		CreatedAt: time.Now(), 
		UpdatedAt: time.Now(),
	}
	feed, err := s.db.AddFeed(context.Background(), params)
	if err != nil{
		return err
	}
	_, err = s.db.CreateFeedFollow(
		context.Background(),
		database.CreateFeedFollowParams{
			ID: uuid.New(),
			UserID: id,
			FeedID: feed.ID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	)
	if err != nil{
		return err
	}
	return nil
}
func feeds(s *state, cmd command) error{
	if len(cmd.args) > 0 {
		return fmt.Errorf("no arguments needed")
	}
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil{
		return err
	}
	for _, feed := range feeds{
		fmt.Println(feed.FeedName, feed.FeedUrl, feed.UserName)
	}
	return nil
}
func follow(s *state, cmd command, user database.User) error{
	if len(cmd.args) != 1{
		return fmt.Errorf("just one url agument needed")
	}
	feed, err := s.db.GetFeedByUrl(context.Background(), cmd.args[0])
	if err != nil{
		return err
	}
	arg := database.CreateFeedFollowParams{
		ID: uuid.New(), 
		UserID: user.ID, 
		FeedID: feed.ID,
		CreatedAt: time.Now(), 
		UpdatedAt: time.Now(),
	}
	_, err = s.db.CreateFeedFollow(context.Background(), arg)
	if err != nil{
		return err
	}
	fmt.Println(user.Name, "is now following", feed.Name)
	return nil
}
func following(s *state, cmd command, user database.User) error{
	follows, err := s.db.GetFeedFollowForUser(context.Background(), user.Name)
	if err != nil{
		return err
	}
	fmt.Println(s.cfg.CurrentUserName, "follows:")
	for _, follow := range follows{
		fmt.Println(follow.FeedName)
	}
	return nil
}
func unfollow(s *state, cmd command, user database.User) error{
	if len(cmd.args) != 1{
		return errors.New("just one url argument needed")
	}
	err := s.db.UnfollowFeedForUser(context.Background(), database.UnfollowFeedForUserParams{Url: cmd.args[0], Name: user.Name})
	if err != nil{
		return nil
	}
	fmt.Println(user.Name, "has unfollowed", cmd.args[0])
	return nil
}
func scrapeFeeds(s *state){
	next_feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil{
		log.Fatal(err)
		return
	}
	err = s.db.MarkFetchedFeed(context.Background(), database.MarkFetchedFeedParams{ID: next_feed.ID, UpdatedAt: time.Now()})
	if err != nil{
		log.Fatal(err)
		return
	}
	result, err := rssfeed.FetchFeed(context.Background(), next_feed.Url)
	if err != nil{
		log.Fatal(err)
		return
	}
	result.Channel.Title = html.UnescapeString(result.Channel.Title)
	result.Channel.Description = html.UnescapeString(result.Channel.Description)
	for _, item := range result.Channel.Item {
		item.Description = html.UnescapeString(item.Description)
		item.Title = html.UnescapeString(item.Title)
	}
	fmt.Println(result)
}


func main(){
	fmt.Println("os arguments",os.Args)
	cfg, err := config.Read() 
	if err != nil {
		fmt.Println("An error occured:", err)
		return
	}
	db, err := sql.Open("postgres", cfg.DbURL)
	dbQueries := database.New(db)
	stateCfg := state{cfg: &cfg, db: dbQueries}
	middlewareLoggedIn := func (handler func(s *state, cmd command, user database.User) error) (func( *state, command) error){
		return func(s *state, cmd command) error {
		user, err := dbQueries.GetUser(context.Background(), cfg.CurrentUserName)
			if err != nil{
				return err
			}
			return handler(s, cmd, user)
		}
	}
	cmds := commands{ handlers: make(map[string]func(*state, command) error)}
	cmds.register("login", handlerLogin)
	cmds.register("register", register)
	cmds.register("reset", reset)
	cmds.register("users", users)
	cmds.register("agg", agg)
	cmds.register("addfeed", middlewareLoggedIn(addfeed))
	cmds.register("feeds", feeds)
	cmds.register("follow", middlewareLoggedIn(follow))
	cmds.register("following", middlewareLoggedIn(following))
	cmds.register("unfollow", middlewareLoggedIn(unfollow))
	if len(os.Args) < 2 {
		log.Fatal("No arguments provided")
		os.Exit(1)
	}
	cmd := command{name: os.Args[1], args: os.Args[2:]}
	err = cmds.run(&stateCfg, cmd)
	if err != nil{
		log.Fatal(err)
		os.Exit(1)
	}
}