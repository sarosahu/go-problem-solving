/**
 * 543. Diameter of Binary Tree

 * Given the root of a binary tree, return the length of the diameter of the tree.

 * The diameter of a binary tree is the length of the longest path between any 
 * two nodes in a tree. This path may or may not pass through the root.

 * The length of a path between two nodes is represented by the number of edges between them.
 *

Example 1:


Input: root = [1,2,3,4,5]
Output: 3
Explanation: 3 is the length of the path [4,2,1,3] or [5,2,1,3].


Example 2:

Input: root = [1,2]
Output: 1
 

Constraints:

The number of nodes in the tree is in the range [1, 104].
-100 <= Node.val <= 100
*/
package bintree

type NodeInfo struct {
    height int
}

func diameterOfBinaryTree2(root *TreeNode) int {
    var maxDia int
    maxDia = 0
    diaHelper(root, &maxDia);
    return maxDia
}

func diaHelper(node *TreeNode, maxDia *int) *NodeInfo {
    if node == nil {
        return &NodeInfo{
            height: -1,
        }
    }
    leftRes := diaHelper(node.Left, maxDia)
    rightRes := diaHelper(node.Right, maxDia)
    currHeight := max(leftRes.height, rightRes.height) + 1
    currDia := leftRes.height + rightRes.height + 2
    *maxDia = max(currDia, *maxDia)

    return &NodeInfo{
        height: currHeight,
    }
}

// This one is better in terms of cleaner and shorter code
func diameterOfBinaryTree(root *TreeNode) int {
    var dia int
    dia = 0
    var height func(node *TreeNode) int
    height = func(node *TreeNode) int {
        if node == nil {
            return -1
        }
        leftRes := height(node.Left)
        rightRes := height(node.Right)
        dia = max(dia, leftRes + rightRes + 2)
        return max(leftRes, rightRes) + 1
    }
    height(root)

    return dia
}