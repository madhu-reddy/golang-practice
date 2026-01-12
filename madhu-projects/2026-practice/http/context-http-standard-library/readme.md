## <ins> Getting Context from Request </ins>
```
func handler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()  // Get context from request
}
```

<br>

## <ins> without-context.go </ins>
![alt text](images/image1.png)

![alt text](images/image2.png)

![alt text](images/image3.png)

![alt text](images/image4.png)

![alt text](images/image5.png)

![alt text](images/image6.png)



<br>

## <ins> with-context.go </ins>
![alt text](images/image7.png)

### --> <ins> About ctx :=context.WithValue(...) and r.WithContext(ctx) </ins>
![alt text](images/image8.png)
![alt text](images/image9.png)
![alt text](images/image10.png)