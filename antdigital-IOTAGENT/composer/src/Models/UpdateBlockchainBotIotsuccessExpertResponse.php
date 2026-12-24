<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\IOTAGENT\Models;

use AlibabaCloud\Tea\Model;

class UpdateBlockchainBotIotsuccessExpertResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'expertId' => 'expert_id',
        'revision' => 'revision',
        'availability' => 'availability',
    ];
    public function validate() {
        Model::validateRequired('expertId', $this->expertId, true);
        Model::validateRequired('revision', $this->revision, true);
        Model::validateRequired('availability', $this->availability, true);
    }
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
        if (null !== $this->expertId) {
            $res['expert_id'] = $this->expertId;
        }
        if (null !== $this->revision) {
            $res['revision'] = $this->revision;
        }
        if (null !== $this->availability) {
            $res['availability'] = $this->availability;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return UpdateBlockchainBotIotsuccessExpertResponse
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
        if(isset($map['expert_id'])){
            $model->expertId = $map['expert_id'];
        }
        if(isset($map['revision'])){
            $model->revision = $map['revision'];
        }
        if(isset($map['availability'])){
            $model->availability = $map['availability'];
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

    // 专家插件ID
    /**
     * @var string
     */
    public $expertId;

    // 乐观修订号，从1开始
    /**
     * @var string
     */
    public $revision;

    // 依赖状态：READY/DISABLED/DEPENDENCY_UNAVAILABLE
    /**
     * @var string
     */
    public $availability;

}
