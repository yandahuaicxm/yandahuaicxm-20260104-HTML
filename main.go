```go
package main

import (
  "fmt"
    "math/rand"
      "time"
      )

      func main() {
        // 初始化随机数生成器
          rand.Seed(time.Now().UnixNano())

            // 创建一个包含数字的切片
              numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

                // 打印切片
                  fmt.Println("Original slice:", numbers)

                    // 使用map来移除重复元素
                      uniqueNumbers := make(map[int]bool)
                        for _, num := range numbers {
                            uniqueNumbers[num] = true
                              }

                                // 创建新的切片
                                  var uniqueSlice []int
                                    for num := range uniqueNumbers {
                                        uniqueSlice = append(uniqueSlice, num)
                                          }

                                            // 打印去重后的切片
                                              fmt.Println("Unique slice:", uniqueSlice)

                                                // 查找切片中的最大值
                                                  max := uniqueSlice[0]
                                                    for _, num := range uniqueSlice {
                                                        if num > max {
                                                              max = num
                                                                  }
                                                                    }

                                                                      // 打印最大值
                                                                        fmt.Println("Max value:", max)

                                                                          // 计算切片的平均值
                                                                            var sum int
                                                                              for _, num := range uniqueSlice {
                                                                                  sum += num
                                                                                    }
                                                                                      avg := float64(sum) / float64(len(uniqueSlice))

                                                                                        // 打印平均值
                                                                                          fmt.Println("Average value:", avg)

                                                                                            // 打印所有偶数
                                                                                              for _, num := range uniqueSlice {
                                                                                                  if num%2 == 0 {
                                                                                                        fmt.Println("Even number:", num)
                                                                                                            }
                                                                                                              }
                                                                                                              
                                                                                                                // 打印所有奇数
                                                                                                                  for _, num := range uniqueSlice {
                                                                                                                      if num%2 != 0 {
                                                                                                                            fmt.Println("Odd number:", num)
                                                                                                                                }
                                                                                                                                  }
                                                                                                                                  }
                                                                                                                                  ```
