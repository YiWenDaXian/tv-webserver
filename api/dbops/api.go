package dbops

import (
	"database/sql"
	"log"
	"time"
	"webserver/api/defs"
	"webserver/api/utils"

	_ "github.com/go-sql-driver/mysql"
)

func AddUserCredential(loginName string, pwd string) error {
	stmtIns, err := dbConn.Prepare("INSERT INTO users (login_name, pwd) VALUES (?, ?)")
	if err != nil {
		log.Printf("AddUserCredential error occurred while preparing statement: %v", err)
		return err
	}
	defer stmtIns.Close()
	stmtIns.Exec(loginName, pwd)
	return nil
}

func GetUserCredential(loginName string) (string, error) {
	stmtOut, err := dbConn.Prepare("SELECT pwd FROM users WHERE login_name = ?")
	if err != nil {
		log.Printf("GetUserCredential error occurred while preparing statement: %v", err)
		return "", err
	}
	defer stmtOut.Close()
	var pwd string
	err = stmtOut.QueryRow(loginName).Scan(&pwd)
	if err != nil && err != sql.ErrNoRows {
		log.Printf("GetUserCredential error occurred while querying row: %v", err)
		return "", err
	}

	return pwd, nil
}
func DeleteUser(loginName string, pwd string) error {
	stmtDel, err := dbConn.Prepare("DELETE FROM users WHERE login_name = ? AND pwd = ?")
	if err != nil {
		log.Printf("DeleteUser error occurred while preparing statement: %v", err)
		return err
	}
	defer stmtDel.Close()
	_, err = stmtDel.Exec(loginName, pwd)
	if err != nil {
		log.Printf("DeleteUser error occurred while executing statement: %v", err)
		return err
	}
	return nil
}

func GetUser(loginName string) (*defs.User, error) {
	stmtOut, err := dbConn.Prepare("SELECT id, pwd FROM users WHERE login_name = ?")
	if err != nil {
		log.Printf("%s", err)
		return nil, err
	}

	var id int
	var pwd string

	err = stmtOut.QueryRow(loginName).Scan(&id, &pwd)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	defer stmtOut.Close()
	if err == sql.ErrNoRows {
		return nil, nil
	}

	res := &defs.User{Id: id, LoginName: loginName, Pwd: pwd}

	return res, nil
}
func AddNewVideo(aid int, name string) (*defs.VideoInfo, error) {
	//create uuid
	vid, err := utils.NewSnowId()
	if err != nil {
		log.Printf("AddNewVideo error occurred while generating video ID: %v", err)
		return nil, err
	}
	//create ctime
	t := time.Now()
	ctime := t.Format("2006-01-02 15:04:05")
	stmt, err := dbConn.Prepare("INSERT INTO video_info (id, author_id, name, display_ctime) VALUES (?, ?, ?, ?)")
	if err != nil {
		log.Printf("AddNewVideo error occurred while preparing statement: %v", err)
		return nil, err
	}
	defer stmt.Close()
	_, err = stmt.Exec(vid, aid, name, ctime)
	if err != nil {
		log.Printf("AddNewVideo error occurred while executing statement: %v", err)
		return nil, err
	}
	return &defs.VideoInfo{Id: vid, AuthorId: aid, Name: name, DisplayCtime: ctime}, nil
}
func GetVideoInfo(vid string) (*defs.VideoInfo, error) {
	stmtOut, err := dbConn.Prepare("SELECT author_id, name, display_ctime FROM video_info WHERE id = ?")
	if err != nil {
		log.Printf("GetVideoInfo error occurred while preparing statement: %v", err)
		return nil, err
	}
	defer stmtOut.Close()
	var aid int
	var name string
	var ctime string
	err = stmtOut.QueryRow(vid).Scan(&aid, &name, &ctime)
	if err != nil {
		log.Printf("GetVideoInfo error occurred while querying row: %v", err)
		return nil, err
	}
	return &defs.VideoInfo{Id: vid, AuthorId: aid, Name: name, DisplayCtime: ctime}, nil
}

func DeleteVideoInfo(vid string) error {
	stmtDel, err := dbConn.Prepare("DELETE FROM video_info WHERE id = ?")
	if err != nil {
		log.Printf("DeleteVideoInfo error occurred while preparing statement: %v", err)
		return err
	}
	defer stmtDel.Close()
	_, err = stmtDel.Exec(vid)
	if err != nil {
		log.Printf("DeleteVideoInfo error occurred while executing statement: %v", err)
		return err
	}
	return nil
}
func AddNewComments(vid string, aid int, context string) error {
	id, err := utils.NewSnowId()
	if err != nil {
		return err
	}
	stmtIns, err := dbConn.Prepare("INSERT INTO comments(id,video_id ,author_id,content) values(?,?,?,?)")
	if err != nil {
		return sql.ErrConnDone
	}
	defer stmtIns.Close()
	_, err = stmtIns.Exec(id, vid, aid, context)

	if err != nil {
		return err
	}
	return nil
}

func ListComments(vid string, from, to int) ([]*defs.Comment, error) {
	stmtOut, err := dbConn.Prepare(`
		SELECT comments.id,users.login_name,comments.content 
		FROM comments
		INNER JOIN users ON comments.author_id =users.id
		WHERE comments.video_id = ? AND comments.time > FROM_UNIXTIME(?) AND comments.time<= FROM_UNIXTIME(?)
	`)
	var res []*defs.Comment
	rows, err := stmtOut.Query(vid, from, to)
	if err != nil {
		return res, err
	}
	defer stmtOut.Close()
	for rows.Next() {
		var id, name, context string
		if err := rows.Scan(&id, &name, &context); err != nil {
			return res, err
		}
		c := &defs.Comment{Id: id, VideoId: vid, Content: context, Author: name}
		res = append(res, c)
	}
	return res, nil
}
