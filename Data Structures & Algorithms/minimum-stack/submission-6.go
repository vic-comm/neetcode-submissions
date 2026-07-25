type MinStack struct {
    min int
    arr []int
    prev_min []int
}

func Constructor() MinStack {
    return MinStack{
        arr: []int{},
        prev_min: []int{},
    }
}

func (this *MinStack) Push(val int) {
    if len(this.arr) == 0 {
        this.min = val
    } else if val < this.min {
        this.prev_min = append(this.prev_min, this.min)
        this.min = val
    }
    this.arr = append(this.arr, val)   
}

func (this *MinStack) Pop() {
    p := this.arr[len(this.arr)-1]
    this.arr = this.arr[:len(this.arr)-1]
    if p == this.min {
        for _, i := range this.arr {
            if i == p {
                return
            }
        }
        if len(this.prev_min) >= 1 {
            this.min = this.prev_min[len(this.prev_min)-1]
            this.prev_min = this.prev_min[0:len(this.prev_min)-1]
        }
    }
}

func (this *MinStack) Top() int {
    return this.arr[len(this.arr)-1]
}

func (this *MinStack) GetMin() int {
    return this.min
}
