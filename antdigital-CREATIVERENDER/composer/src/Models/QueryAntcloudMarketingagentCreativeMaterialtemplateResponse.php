<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

class QueryAntcloudMarketingagentCreativeMaterialtemplateResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'status' => 'status',
        'materialId' => 'material_id',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->reqMsgId) {
            $res['req_msg_id'] = $this->reqMsgId;
        }
        if (null !== $this->resultCode) {
            $res['result_code'] = $this->resultCode;
        }
        if (null !== $this->resultMsg) {
            $res['result_msg'] = $this->resultMsg;
        }
        if (null !== $this->status) {
            $res['status'] = $this->status;
        }
        if (null !== $this->materialId) {
            $res['material_id'] = $this->materialId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryAntcloudMarketingagentCreativeMaterialtemplateResponse
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['req_msg_id'])){
            $model->reqMsgId = $map['req_msg_id'];
        }
        if(isset($map['result_code'])){
            $model->resultCode = $map['result_code'];
        }
        if(isset($map['result_msg'])){
            $model->resultMsg = $map['result_msg'];
        }
        if(isset($map['status'])){
            $model->status = $map['status'];
        }
        if(isset($map['material_id'])){
            $model->materialId = $map['material_id'];
        }
        return $model;
    }
    // 请求唯一ID，用于链路跟踪和问题排查
    /**
     * @var string
     */
    public $reqMsgId;

    // 结果码，一般OK表示调用成功
    /**
     * @var string
     */
    public $resultCode;

    // 异常信息的文本描述
    /**
     * @var string
     */
    public $resultMsg;

    // PENDING（排队中）、PROCESSING（处理中）、FAILED（处理失败）、SUBMIT_UNKNOWN（提交结果待核查，请勿重复提交）。查询时确认任务处理成功后，才存为参考素材；保存成功返回 COMPLETED 和 material_id。其他状态只返回 status。
    /**
     * @var string
     */
    public $status;

    // 仅当 status 为 COMPLETED 时返回。查询确认处理成功后，将模板存为参考素材（REFERENCE_STYLE）所得的素材 ID，可用于后续创作引用。按 task_id 仅保存一份，重复或并发查询均复用同一 material_id。
    /**
     * @var string
     */
    public $materialId;

}
