package models

type Music struct {
	Id        string `xorm:"'id' pk varchar(36)"`
	Name      string `xorm:"'name' notnull varchar(255)"`
	Mp3Path   string `xorm:"'mp3path' notnull varchar(255)"`
	CoverBlob []byte `xorm:"'cover' longblob notnull"`
	Artist    string `xorm:"'artist' notnull varchar(255)"`
}

func AddMusic(uuid, name, mp3Path, artist string, coverBlob []byte) (int64, error) {
	music := Music{
		Id:        uuid,
		Name:      name,
		Mp3Path:   mp3Path,
		CoverBlob: coverBlob,
		Artist:    artist,
	}
	return Db.Insert(&music)
}

func GetCoverByUUID(uuid string) ([]byte, error) {
	music := Music{}
	has, err := Db.Where("id = ?", uuid).Get(&music)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return music.CoverBlob, nil
}

func GetMusicInfoAll() ([]Music, error) {
	var music []Music
	err := Db.Cols("id", "name", "mp3path", "artist").Find(&music)
	return music, err
}

func DeleteMusicByUUID(uuid string) (int64, error) {
	music := Music{}
	return Db.Where("id = ?", uuid).Delete(&music)
}
