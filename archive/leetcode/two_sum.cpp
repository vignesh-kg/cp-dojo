#include <bits/stdc++.h>
using namespace std;

vector<int> twoSum(vector<int>& nums, int target) {
    unordered_map<int, int> diff_map;
    int diff;
    for(int i = 0; i < nums.size(); ++i){
        diff = target - nums[i];
        if(diff_map.contains(diff)){
            return {diff_map[diff], i};
        }
        diff_map[nums[i]] = i;
    }
    return {-1, -1};
}

int main(){
    ios_base::sync_with_stdio(false);
    cin.tie(nullptr);

    vector<int> nums = {2, 7, 11, 15};
    vector<int> res = twoSum(nums, 18);

    for(int i = 0; i < res.size(); ++i){
        cout << res[i] << " ";
    }
    cout << "\n";

    return 0;
}