package Controller

import (
	"fmt"
	"math/rand"
)

type BranchController struct {

}

func (BranchController) CreateCbsNumber(accountType string,branchCode string,khate string) string {
	// $cbsac = '1'.str_pad($customer->HBRCD,3,0,STR_PAD_LEFT).str_pad('20',3,0,STR_PAD_LEFT).str_pad(($khate+1),6,0,STR_PAD_LEFT).rand(1,9);
	//
	//                while (Saving::where('cbsac',$cbsac)->count() != 0 ){
	//                    $cbsac = '1'.str_pad($customer->HBRCD,3,0,STR_PAD_LEFT).str_pad('20',3,0,STR_PAD_LEFT).str_pad(($khate+1),6,0,STR_PAD_LEFT).rand(1,9);
	//                }
	//generate a unique cbs number based on the account type, branch code and khate number

	cbsNumber := "1"+ fmt.Sprintf("%03s", branchCode) + fmt.Sprintf("%03s", accountType) + fmt.Sprintf("%06s", khate) + fmt.Sprintf("%d", 1+rand.Intn(9))

	return cbsNumber


}
