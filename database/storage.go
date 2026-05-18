package database

type Record struct{
	ID               int    
	Name             string 
	Price            int    
	InStock          bool   
}

var records []Record

func SaveRecords(newRecords []Record) error{

	records = make([]Record, len(newRecords))
	copy(records,newRecords)
	
	return nil
}

func LoadRecords() ([]Record,error){

	result := make([]Record, len(records))
	copy(result, records)

	return result, nil
}
