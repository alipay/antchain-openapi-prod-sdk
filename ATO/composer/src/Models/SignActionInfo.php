<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

class SignActionInfo extends Model {
    protected $_name = [
        'capability' => 'capability',
        'actionUrl' => 'action_url',
        'initiateResult' => 'initiate_result',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->capability) {
            $res['capability'] = $this->capability;
        }
        if (null !== $this->actionUrl) {
            $res['action_url'] = $this->actionUrl;
        }
        if (null !== $this->initiateResult) {
            $res['initiate_result'] = $this->initiateResult;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return SignActionInfo
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['capability'])){
            $model->capability = $map['capability'];
        }
        if(isset($map['action_url'])){
            $model->actionUrl = $map['action_url'];
        }
        if(isset($map['initiate_result'])){
            $model->initiateResult = $map['initiate_result'];
        }
        return $model;
    }
    // 能力：WITHHOLD 代扣签约 / PREAUTH 预授权冻结 / CONTRACT 合同签署
    /**
     * @example WITHHOLD
     * @var string
     */
    public $capability;

    // 拉起参数：代扣为支付宝签约串、预授权为 orderStr、合同为签署链接。须原样传给淘宝小程序唤起对应页面；仅代表可拉起，不代表签约成功
    /**
     * @example orderStr
     * @var string
     */
    public $actionUrl;

    // PENDING 已受理且已返回拉起参数；FAIL 项不再重复返回拉起参数，须重新下单
    /**
     * @example PENDING
     * @var string
     */
    public $initiateResult;

}
