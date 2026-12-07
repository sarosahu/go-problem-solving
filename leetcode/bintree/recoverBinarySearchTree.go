/**
 * 99. Recover Binary Search Tree

 * You are given the root of a binary search tree (BST), where the values of exactly two nodes 
 * of the tree were swapped by mistake. Recover the tree without changing its structure.

 Example 1:


Input: root = [1,3,null,null,2]
Output: [3,1,null,null,2]
Explanation: 3 cannot be a left child of 1 because 3 > 1. Swapping 1 and 3 makes the BST valid.
Example 2:


Input: root = [3,1,4,null,null,2]
Output: [2,1,4,null,null,3]
Explanation: 2 cannot be in the right subtree of 3 because 2 < 3. Swapping 2 and 3 makes the BST valid.
 

Constraints:

The number of nodes in the tree is in the range [2, 1000].
-2^31 <= Node.val <= 2^31 - 1

Follow up: A solution using O(n) space is pretty straight-forward. Could you devise a constant O(1) space solution?
 */
package bintree

func recoverTree2(root *TreeNode)  {
    stk := Stack[*TreeNode]{}
    var x, y, pred *TreeNode
    curr := root
    for curr != nil || !stk.IsEmpty() {
        if curr != nil {
            stk.Push(curr)
            curr = curr.Left
        } else {
            curr, _ = stk.Pop()
            if pred != nil && curr.Val < pred.Val {
                y = curr
                if x == nil {
                    x = pred
                } else {
                    break
                }
            }
            pred = curr
            curr = curr.Right
        }
    }
    //swap(x, y)
    x.Val, y.Val = y.Val, x.Val
}

func swap(x, y *TreeNode) {
    tmp := x.Val
    x.Val = y.Val
    y.Val = tmp
}

func recoverTree(root *TreeNode)  {
    var prev, first, second *TreeNode
    var inorder func(*TreeNode)

    inorder = func(n *TreeNode) {
        if n == nil {
            return
        }
        inorder(n.Left)
        // 1 2 3 4 5
        // 1 4 3 2 5
        if prev != nil && prev.Val > n.Val {
            if first == nil {
                first = prev
            }
            second = n
        }
        prev = n
        inorder(n.Right)
    }
    inorder(root)
    first.Val, second.Val = second.Val, first.Val
    return
}