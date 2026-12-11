<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\MEDISAAS\Models;

use AlibabaCloud\Tea\Model;

use AntChain\MEDISAAS\Models\RejectDetail;

class ImportAntdigitalIntellidoctorHealthInsightsResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'accepted' => 'accepted',
        'rejected' => 'rejected',
        'errors' => 'errors',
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
        if (null !== $this->accepted) {
            $res['accepted'] = $this->accepted;
        }
        if (null !== $this->rejected) {
            $res['rejected'] = $this->rejected;
        }
        if (null !== $this->errors) {
            $res['errors'] = [];
            if(null !== $this->errors && is_array($this->errors)){
                $n = 0;
                foreach($this->errors as $item){
                    $res['errors'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ImportAntdigitalIntellidoctorHealthInsightsResponse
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
        if(isset($map['accepted'])){
            $model->accepted = $map['accepted'];
        }
        if(isset($map['rejected'])){
            $model->rejected = $map['rejected'];
        }
        if(isset($map['errors'])){
            if(!empty($map['errors'])){
                $model->errors = [];
                $n = 0;
                foreach($map['errors'] as $item) {
                    $model->errors[$n++] = null !== $item ? RejectDetail::fromMap($item) : $item;
                }
            }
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

    // 成功接收入库的数据条数
    /**
     * @var int
     */
    public $accepted;

    // 校验不通过被拒绝条数
    /**
     * @var int
     */
    public $rejected;

    // 拒绝明细列表（仅 rejected > 0 时返回）
    /**
     * @var RejectDetail[]
     */
    public $errors;

}
