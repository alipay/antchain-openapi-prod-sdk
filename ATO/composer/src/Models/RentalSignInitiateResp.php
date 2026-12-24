<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

use AntChain\ATO\Models\SignActionInfo;

class RentalSignInitiateResp extends Model {
    protected $_name = [
        'signStatus' => 'sign_status',
        'actions' => 'actions',
    ];
    public function validate() {}
    public function toMap() {
        $res = [];
        if (null !== $this->signStatus) {
            $res['sign_status'] = $this->signStatus;
        }
        if (null !== $this->actions) {
            $res['actions'] = [];
            if(null !== $this->actions && is_array($this->actions)){
                $n = 0;
                foreach($this->actions as $item){
                    $res['actions'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        return $res;
    }
    /**
     * @param array $map
     * @return RentalSignInitiateResp
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['sign_status'])){
            $model->signStatus = $map['sign_status'];
        }
        if(isset($map['actions'])){
            if(!empty($map['actions'])){
                $model->actions = [];
                $n = 0;
                foreach($map['actions'] as $item) {
                    $model->actions[$n++] = null !== $item ? SignActionInfo::fromMap($item) : $item;
                }
            }
        }
        return $model;
    }
    // 受理后的签约单状态,首次受理为 SIGNING
    /**
     * @example SIGNING
     * @var string
     */
    public $signStatus;

    // 本次受理返回的拉起参数列表，一个能力一条；空列表表示本次受理没有可返回的拉起参数（如重复受理）
    /**
     * @example [{"capability":"PREAUTH","actionUrl":"orderStr=2026111200012345PREAUTH","initiateResult":"PENDING"},{"capability":"WITHHOLD","actionUrl":"signStr=2026111200012345WITHHOLD","initiateResult":"PENDING"}]
     * @var SignActionInfo[]
     */
    public $actions;

}
