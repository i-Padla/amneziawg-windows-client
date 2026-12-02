package ui  
  
import (  
	"github.com/lxn/walk"  
	"golang.org/x/sys/windows/registry"  
  
	"github.com/amnezia-vpn/amneziawg-windows-client/l18n"  
)  
  
const adminRegKey = `Software\AmneziaWG`  
  
type OptionsPage struct {  
	*walk.TabPage  
	intersectCB *walk.CheckBox  
	scriptsCB   *walk.CheckBox  
}  
  
func readAdminBool(name string) bool {  
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, adminRegKey, registry.QUERY_VALUE)  
	if err != nil {  
		return false  
	}  
	defer k.Close()  
	v, _, err := k.GetIntegerValue(name)  
	return err == nil && v != 0  
}  
  
func writeAdminBool(name string, on bool) error {  
	k, _, err := registry.CreateKey(registry.LOCAL_MACHINE, adminRegKey, registry.SET_VALUE)  
	if err != nil {  
		return err  
	}  
	defer k.Close()  
	var v uint32  
	if on {  
		v = 1  
	}  
	return k.SetDWordValue(name, v)  
}  
  
func NewOptionsPage() (*OptionsPage, error) {  
	op := &OptionsPage{}  
	var err error  
	var disposables walk.Disposables  
	defer disposables.Treat()  
  
	if op.TabPage, err = walk.NewTabPage(); err != nil {  
		return nil, err  
	}  
	disposables.Add(op)  
	op.SetTitle(l18n.Sprintf("Options"))  
	op.SetLayout(walk.NewVBoxLayout())  
  
	if op.intersectCB, err = walk.NewCheckBox(op); err != nil {  
		return nil, err  
	}  
	op.intersectCB.SetText(l18n.Sprintf("Allow &intersecting routes (run multiple tunnels with overlapping AllowedIPs)"))  
	op.intersectCB.SetChecked(readAdminBool("AllowIntersectingRoutes"))  
	op.intersectCB.CheckedChanged().Attach(func() {  
		writeAdminBool("AllowIntersectingRoutes", op.intersectCB.Checked())  
	})  
  
	if op.scriptsCB, err = walk.NewCheckBox(op); err != nil {  
		return nil, err  
	}  
	op.scriptsCB.SetText(l18n.Sprintf("Allow &dangerous script execution (PreUp/PostUp/PreDown/PostDown)"))  
	op.scriptsCB.SetToolTipText(l18n.Sprintf("Scripts run as Local System with full privileges. Enable only if you trust the tunnel configurations."))  
	op.scriptsCB.SetChecked(readAdminBool("DangerousScriptExecution"))  
	op.scriptsCB.CheckedChanged().Attach(func() {  
		writeAdminBool("DangerousScriptExecution", op.scriptsCB.Checked())  
	})  
  
	walk.NewVSpacer(op)  
	disposables.Spare()  
	return op, nil  
}
