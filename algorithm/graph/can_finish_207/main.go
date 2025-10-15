package main

func canFinish(numCourses int, prerequisites [][]int) bool {
	length := len(prerequisites)
	preMap := make(map[int][]int)
	inDegree := make([]int, numCourses)

	// 构建邻接表，然后记录一下所有元素的inDegree
	for i := 0; i < length; i++ {
		inDegree[prerequisites[i][0]]++

		if len(preMap[prerequisites[i][1]]) == 0 { // 如果此时不存在，则创建一个新的
			preMap[prerequisites[i][1]] = append([]int{}, prerequisites[i][0])
		} else {
			preMap[prerequisites[i][1]] = append(preMap[prerequisites[i][1]], prerequisites[i][0])
		}
	}

	queue := make([]int, 0)
	// 将没有入度的节点加入到列表当中
	for i := range inDegree {
		if inDegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	count := 0 // 当前修的课程
	for len(queue) != 0 {
		// 取出当前的课程
		curCour := queue[0]
		queue = queue[1:]
		count++
		// 取出当前课程的后续课程
		behCours := preMap[curCour]

		for i := range behCours {
			// 取出课程
			inDegree[behCours[i]]--
			if inDegree[behCours[i]] == 0 { // 如果取出之后没有前置课程了，则将当前的元素入队
				queue = append(queue, behCours[i])
			}
		}
	}

	return count == numCourses
}
func main() {

}
