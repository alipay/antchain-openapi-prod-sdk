<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\RESOLVESERVICE\Models;

use AlibabaCloud\Tea\Model;

class QueryCustomerOutcallResponse extends Model {
    protected $_name = [
        'reqMsgId' => 'req_msg_id',
        'resultCode' => 'result_code',
        'resultMsg' => 'result_msg',
        'flag' => 'flag',
        'code' => 'code',
        'msg' => 'msg',
        'data' => 'data',
        'canCall' => 'can_call',
        'reason' => 'reason',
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
        if (null !== $this->flag) {
            $res['flag'] = $this->flag;
        }
        if (null !== $this->code) {
            $res['code'] = $this->code;
        }
        if (null !== $this->msg) {
            $res['msg'] = $this->msg;
        }
        if (null !== $this->data) {
            $res['data'] = $this->data;
        }
        if (null !== $this->canCall) {
            $res['can_call'] = $this->canCall;
        }
        if (null !== $this->reason) {
            $res['reason'] = $this->reason;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return QueryCustomerOutcallResponse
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
        if(isset($map['flag'])){
            $model->flag = $map['flag'];
        }
        if(isset($map['code'])){
            $model->code = $map['code'];
        }
        if(isset($map['msg'])){
            $model->msg = $map['msg'];
        }
        if(isset($map['data'])){
            $model->data = $map['data'];
        }
        if(isset($map['can_call'])){
            $model->canCall = $map['can_call'];
        }
        if(isset($map['reason'])){
            $model->reason = $map['reason'];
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

    // S:成功,F:失败
    /**
     * @var string
     */
    public $flag;

    // 0:成功,1:失败
    /**
     * @var int
     */
    public $code;

    // 成功or失败
    /**
     * @var string
     */
    public $msg;

    // true : 逾期 false: 不逾期
    /**
     * @var bool
     */
    public $data;

    // 是否可拨打
    /**
     * @var bool
     */
    public $canCall;

    // 不可拨打原因枚举(canCall=true 时为空/OK),枚举结果码参考外部结果码展示信息
    /**
     * @var string
     */
    public $reason;

}
