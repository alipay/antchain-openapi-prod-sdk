<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\CREATIVERENDER\Models;

use AlibabaCloud\Tea\Model;

class SaveAntcloudMarketingagentCreativeChunkRequest extends Model {
    protected $_name = [
        'authToken' => 'auth_token',
        'uploadId' => 'upload_id',
    ];
    public function validate() {
        Model::validateRequired('uploadId', $this->uploadId, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->authToken) {
            $res['auth_token'] = $this->authToken;
        }
        if (null !== $this->uploadId) {
            $res['upload_id'] = $this->uploadId;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return SaveAntcloudMarketingagentCreativeChunkRequest
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['auth_token'])){
            $model->authToken = $map['auth_token'];
        }
        if(isset($map['upload_id'])){
            $model->uploadId = $map['upload_id'];
        }
        return $model;
    }
    // OAuth模式下的授权token
    /**
     * @var string
     */
    public $authToken;

    // 分片上传会话ID
    /**
     * @var string
     */
    public $uploadId;

}
