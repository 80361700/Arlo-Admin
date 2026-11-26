package engine

import (
	"context"
	"fmt"
	"time"

	"arlo-admin/internal/modules/flow/model"
)

// CanWithdrawConsentHis 二期：节点已归档、下游尚无人工办理时，可撤回本人同意意见。
// 当前仅支持线性路径（无并行/包容 gateToken）；子流程下游一律拒绝。
func CanWithdrawConsentHis(
	userID uint64,
	me *model.FlowHisTaskActor,
	his *model.FlowHisTask,
	inst *model.FlowInstance,
	hisAfter []model.FlowHisTask,
	hisActorsByHis map[uint64][]model.FlowHisTaskActor,
	actives []model.FlowTask,
	activeActors map[uint64][]model.FlowTaskActor,
) error {
	if me == nil || his == nil {
		return fmt.Errorf("办理记录不存在")
	}
	if me.ActorState != model.ActorAgree {
		return fmt.Errorf("仅可撤回已同意的办理意见")
	}
	if me.ActorID != userID && me.AgentID != userID {
		return fmt.Errorf("仅可撤回本人或代批办理的意见")
	}
	if inst == nil || inst.InstanceState != model.InstActive {
		return fmt.Errorf("流程已结束，无法撤回")
	}
	if his.TaskType != model.TaskMajor || his.NodeType != NodeApproval || his.TaskState != model.TaskComplete {
		return fmt.Errorf("仅可撤回已完成的审批节点意见")
	}
	if his.GateToken != "" {
		return fmt.Errorf("并行/包容分支内已流转节点暂不支持撤回")
	}
	for _, h := range hisAfter {
		if h.ID <= his.ID {
			continue
		}
		if h.GateToken != "" {
			return fmt.Errorf("下游已进入并行/包容分支，无法撤回")
		}
		if h.TaskType == model.TaskSub || h.NodeType == NodeSubProcess {
			return fmt.Errorf("下游已启动子流程，无法撤回")
		}
		if h.TaskType == model.TaskMajor && h.NodeType == NodeApproval {
			for _, a := range hisActorsByHis[h.ID] {
				if isHumanDecisionActor(a.ActorID, a.ActorState) {
					return fmt.Errorf("后续审批人已办理，无法撤回")
				}
			}
		}
	}
	for _, t := range actives {
		if t.GateToken != "" {
			return fmt.Errorf("下游已进入并行/包容分支，无法撤回")
		}
		if t.TaskType == model.TaskSub || t.NodeType == NodeSubProcess {
			return fmt.Errorf("下游已启动子流程，无法撤回")
		}
		if t.TaskType == model.TaskMajor && t.NodeType == NodeApproval {
			for _, a := range activeActors[t.ID] {
				if isHumanDecisionActor(a.ActorID, a.ActorState) {
					return fmt.Errorf("后续审批人已办理，无法撤回")
				}
			}
		}
	}
	return nil
}

func isHumanDecisionActor(actorID uint64, state int8) bool {
	if actorID == 0 {
		return false
	}
	return state == model.ActorAgree || state == model.ActorRefuse
}

// WithdrawConsentFromHis 二期：拆掉未办理下游，反归档本审批节点，撤回人回到待办。
func (e *Engine) WithdrawConsentFromHis(ctx context.Context, hisActorID, userID uint64) error {
	me, err := e.Repo.GetHisTaskActor(ctx, hisActorID)
	if err != nil {
		return fmt.Errorf("办理记录不存在")
	}
	his, err := e.Repo.GetHisTask(ctx, me.HisTaskID)
	if err != nil {
		return fmt.Errorf("办理记录不存在")
	}
	inst, err := e.Repo.GetInstance(ctx, his.InstanceID)
	if err != nil {
		return err
	}
	hisList, err := e.Repo.ListHisTasks(ctx, his.InstanceID)
	if err != nil {
		return err
	}
	allHisActors, err := e.Repo.ListHisActorsByInstance(ctx, his.InstanceID)
	if err != nil {
		return err
	}
	hisActorsByHis := map[uint64][]model.FlowHisTaskActor{}
	for _, a := range allHisActors {
		hisActorsByHis[a.HisTaskID] = append(hisActorsByHis[a.HisTaskID], a)
	}
	actives, err := e.Repo.ListActiveTasksByInstance(ctx, his.InstanceID)
	if err != nil {
		return err
	}
	activeActors := map[uint64][]model.FlowTaskActor{}
	for _, t := range actives {
		as, e2 := e.Repo.ListTaskActors(ctx, t.ID)
		if e2 != nil {
			return e2
		}
		activeActors[t.ID] = as
	}
	hisAfter := make([]model.FlowHisTask, 0)
	for _, h := range hisList {
		if h.ID > his.ID {
			hisAfter = append(hisAfter, h)
		}
	}
	if err := CanWithdrawConsentHis(userID, me, his, inst, hisAfter, hisActorsByHis, actives, activeActors); err != nil {
		return err
	}

	// 1) 拆下游活动任务（线性路径下均为本节点之后）
	for _, t := range actives {
		if err := e.Repo.DeleteTask(ctx, t.ID); err != nil {
			return err
		}
	}
	// 2) 拆下游历史（抄送/延时/触发器/自动节点等）
	for _, h := range hisAfter {
		if err := e.Repo.DeleteHisTaskCascade(ctx, h.ID); err != nil {
			return err
		}
	}
	// 3) 本节点历史参与人（反归档前取出）
	srcActors := hisActorsByHis[his.ID]
	if len(srcActors) == 0 {
		srcActors, err = e.Repo.ListHisActorsByHisTask(ctx, his.ID)
		if err != nil {
			return err
		}
	}
	if err := e.Repo.DeleteHisTaskCascade(ctx, his.ID); err != nil {
		return err
	}

	// 4) 重建活动审批任务
	now := time.Now()
	task := &model.FlowTask{
		InstanceID:  his.InstanceID,
		NodeKey:     his.NodeKey,
		NodeName:    his.NodeName,
		NodeType:    his.NodeType,
		TaskType:    model.TaskMajor,
		TaskState:   model.TaskActive,
		ExamineMode: his.ExamineMode,
		FromNodeKey: his.FromNodeKey,
		GateToken:   his.GateToken,
		Payload:     his.Payload,
		CreatedAt:   his.CreatedAt,
		UpdatedAt:   now,
	}
	if task.CreatedAt.IsZero() {
		task.CreatedAt = now
	}
	mode := his.ExamineMode
	if mode == 0 {
		mode = 1
	}
	actors := make([]model.FlowTaskActor, 0, len(srcActors))
	for _, ha := range srcActors {
		a := model.FlowTaskActor{
			InstanceID: his.InstanceID,
			ActorID:    ha.ActorID,
			ActorName:  ha.ActorName,
			ActorType:  ha.ActorType,
			ActorState: ha.ActorState,
			Weight:     ha.Weight,
			AgentID:    ha.AgentID,
			Opinion:    ha.Opinion,
			FinishTime: ha.FinishTime,
			CreatedAt:  ha.CreatedAt,
			UpdatedAt:  now,
		}
		if a.CreatedAt.IsZero() {
			a.CreatedAt = now
		}
		reset := false
		switch mode {
		case 3: // 或签：同意人 + 被 Skip 的人全部回到待办
			if ha.ID == me.ID || ha.ActorState == model.ActorSkip {
				reset = true
			}
		case 2: // 会签：仅撤回人回到待办
			if ha.ID == me.ID {
				reset = true
			}
		default: // 依次：撤回人及之后权重回到待办
			if ha.ID == me.ID || ha.Weight > me.Weight {
				reset = true
			}
		}
		if reset {
			a.ActorState = model.ActorPending
			a.Opinion = ""
			a.FinishTime = nil
			a.AgentID = 0
		}
		actors = append(actors, a)
	}
	if err := e.Repo.CreateTask(ctx, task, actors); err != nil {
		return err
	}

	inst.CurrentNodeKey = his.NodeKey
	inst.CurrentNodeName = his.NodeName
	if err := e.Repo.UpdateInstance(ctx, inst); err != nil {
		return err
	}
	refreshed, _ := e.Repo.ListTaskActors(ctx, task.ID)
	e.notifyPendingArrival(ctx, inst, task, refreshed)
	return nil
}
