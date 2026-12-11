type MinStack struct {
	Stack []int
}

func Constructor() MinStack {
	return MinStack{Stack:[]int{}}
}

func (this *MinStack) Push(val int) {
	this.Stack = append(this.Stack, val)
}

func (this *MinStack) Pop() {
	this.Stack = this.Stack[0:len(this.Stack)-1]
}

func (this *MinStack) Top() int {
	return this.Stack[len(this.Stack)-1]
}

func (this *MinStack) GetMin() int {
	min := 1<<63 - 1
	for _, v := range this.Stack{
		if v < min {
			min = v
		}
	}
	return min
}
