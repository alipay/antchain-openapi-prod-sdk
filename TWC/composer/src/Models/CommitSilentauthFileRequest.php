<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\TWC\Models;

use AlibabaCloud\Tea\Model;

class CommitSilentauthFileRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'productInstanceId' => 'product_instance_id',
        'authId' => 'auth_id',
        'authFileId' => 'auth_file_id',
    ];
    public function validate() {
        Model::validateRequired('authId', $this->authId, true);
        Model::validateRequired('authFileId', $this->authFileId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->productInstanceId) {
            $res['product_instance_id'] = $this->productInstanceId;
        }
        if (null !== $this->authId) {
            $res['auth_id'] = $this->authId;
        }
        if (null !== $this->authFileId) {
            $res['auth_file_id'] = $this->authFileId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return CommitSilentauthFileRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['product_instance_id'])){
            $model->productInstanceId = $map['product_instance_id'];
        }
        if(isset($map['auth_id'])){
            $model->authId = $map['auth_id'];
        }
        if(isset($map['auth_file_id'])){
            $model->authFileId = $map['auth_file_id'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    /**
     * @var string
     */
    public $productInstanceId;

    // 授权流程ID
    /**
     * @var string
     */
    public $authId;

    // 授权文件id
    /**
     * @var string
     */
    public $authFileId;

}
