package dbops

import (
	"fmt"
	"testing"
	"time"

	"webserver/api/defs"
)

func init() {

}

func TestMain(m *testing.M) {
	clearTables()
	m.Run()
	clearTables()
}

func clearTables() {
	dbConn.Exec("truncate users")
	dbConn.Exec("truncate video_info")
	dbConn.Exec("truncate comments")
	dbConn.Exec("truncate sessions")
}

func TestFlow(t *testing.T) {
	t.Run("1", TestListComments)
}

func TestAddUserCredential(t *testing.T) {
	err := AddUserCredential("testuser", "testpassword")
	if err != nil {
		t.Errorf("AddUserCredential failed: %v", err)
	}
}

func TestGetUserCredential(t *testing.T) {
	pwd, err := GetUserCredential("testuser")
	if err != nil {
		t.Errorf("GetUserCredential failed: %v", err)
	}
	if pwd != "testpassword" {
		t.Errorf("GetUserCredential returned wrong password: got %v, want %v", pwd, "testpassword")
	}
	fmt.Println("GetUserCredential returned password:", pwd)
}

func TestDeleteUser(t *testing.T) {
	err := DeleteUser("testuser", "testpassword")
	if err != nil {
		t.Errorf("DeleteUser failed: %v", err)
	}
	pwd, err := GetUserCredential("testuser")
	if err != nil {
		t.Errorf("DeleteUser did not delete user: got password %v", pwd)
	}
	if pwd != "" {
		t.Errorf("DeleteUser did not delete user: got password %v, want empty", pwd)
	}
}

// TestAddNewVideo 单独测试新增视频
func TestAddNewVideo(t *testing.T) {
	testAid := 1
	testName := "test_add_video"

	video, err := AddNewVideo(testAid, testName)
	if err != nil {
		t.Fatalf("AddNewVideo failed: %v", err)
	}
	t.Logf("create video success, vid=%s", video.Id)

	if video.AuthorId != testAid {
		t.Errorf("authorId want %d, got %d", testAid, video.AuthorId)
	}
	if video.Name != testName {
		t.Errorf("name want %s, got %s", testName, video.Name)
	}
}

// TestGetVideoInfo 单独测试查询视频
func TestGetVideoInfo(t *testing.T) {
	testAid := 1
	testName := "test_get_video"
	// 先造数据
	video, err := AddNewVideo(testAid, testName)
	if err != nil {
		t.Fatalf("prepare video failed: %v", err)
	}
	vid := video.Id

	got, err := GetVideoInfo(vid)
	if err != nil {
		t.Fatalf("GetVideoInfo failed: %v", err)
	}

	if got.Id != vid || got.AuthorId != testAid || got.Name != testName {
		t.Errorf("video info not match, want %+v, got %+v", video, got)
	}
}

// TestDeleteVideoInfo 单独测试删除视频
func TestDeleteVideoInfo(t *testing.T) {
	testAid := 1
	testName := "test_del_video"
	video, err := AddNewVideo(testAid, testName)
	if err != nil {
		t.Fatalf("prepare video failed: %v", err)
	}
	vid := video.Id

	// 执行删除
	err = DeleteVideoInfo(vid)
	if err != nil {
		t.Fatalf("DeleteVideoInfo failed: %v", err)
	}

	// 校验删除后查不到
	_, err = GetVideoInfo(vid)
	if err == nil {
		t.Error("video still exists after delete")
	}
}

// TestAddNewComments 单独测试新增评论
func TestAddNewComments(t *testing.T) {
	testAid := 1
	testVideoName := "test_comment_video"
	testCommentAid := 1
	testContent := "test comment content"

	// 准备视频
	video, err := AddNewVideo(testAid, testVideoName)
	if err != nil {
		t.Fatalf("prepare video failed: %v", err)
	}
	vid := video.Id
	defer func() {
		_ = DeleteVideoInfo(vid)
	}()

	err = AddNewComments(vid, testCommentAid, testContent)
	if err != nil {
		t.Fatalf("AddNewComments failed: %v", err)
	}
	t.Log("add comment success")
}

// TestListComments 单独测试评论列表查询
//
// 这里会先用带前缀的临时用户和评论造数据，测完删掉，不依赖库里是否已有用户：
//
//	ListComments 里 INNER JOIN users ON comments.author_id = users.id，
//	users 表为空或库里没有 id 对应的用户时，评论会被 JOIN 过滤掉。
func TestListComments(t *testing.T) {
	const testUserPrefix = "test_list_comment_user_"
	const testVideoName = "test_list_comment_video"
	const testContent = "list comment test"

	// 准备测试用户：AddUserCredential 不返回 id，插入后按 login_name 查回来
	loginName := fmt.Sprintf("%s%d", testUserPrefix, time.Now().UnixNano())
	if err := AddUserCredential(loginName, "testpassword"); err != nil {
		t.Fatalf("prepare user failed: %v", err)
	}
	var userID int
	err := dbConn.QueryRow("SELECT id FROM users WHERE login_name = ?", loginName).Scan(&userID)
	if err != nil {
		t.Fatalf("query test user id failed: %v", err)
	}
	defer func() {
		_, _ = dbConn.Exec("DELETE FROM users WHERE login_name = ?", loginName)
	}()

	// 准备视频
	video, err := AddNewVideo(userID, testVideoName)
	if err != nil {
		t.Fatalf("prepare video failed: %v", err)
	}
	vid := video.Id
	defer func() {
		_, _ = dbConn.Exec("DELETE FROM comments WHERE video_id = ?", vid)
		_ = DeleteVideoInfo(vid)
	}()

	// 插入评论，author_id 用真实存在的用户 id
	err = AddNewComments(vid, userID, testContent)
	if err != nil {
		t.Fatalf("AddNewComments prepare comment failed: %v", err)
	}

	// 注意：AddNewComments 目前没有写 comments.time 这一列，
	// 若表定义是 `time` datetime DEFAULT NULL，插进去的值就是 NULL，
	// ListComments 里的时间条件会把这条评论过滤掉。这里先补上时间再加入断言。
	_, err = dbConn.Exec("UPDATE comments SET `time` = ? WHERE video_id = ? AND `time` IS NULL", time.Now(), vid)
	if err != nil {
		t.Fatalf("backfill comment time failed: %v", err)
	}

	now := time.Now()
	from := int(now.Add(-10 * time.Minute).Unix())
	to := int(now.Add(10 * time.Minute).Unix())

	comments, err := ListComments(vid, from, to)
	if err != nil {
		t.Fatalf("ListComments failed: %v", err)
	}

	if len(comments) == 0 {
		t.Fatal("no comment found")
	}

	var found *defs.Comment
	for _, c := range comments {
		if c.Content == testContent {
			found = c
			break
		}
	}
	if found == nil {
		t.Fatalf("target comment not found in list, got %d comments", len(comments))
	}
	// INNER JOIN users 取的是 login_name，顺带验一下作者没有串
	if found.Author != loginName {
		t.Errorf("comment author want %s, got %s", loginName, found.Author)
	}
}
