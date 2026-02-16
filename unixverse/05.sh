awk 'BEGIN{FS = ","} {print $2}' movies.csv | tr '[:lower:]' '[:upper:]' 
