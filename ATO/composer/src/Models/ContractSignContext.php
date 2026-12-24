<?php

// This file is auto-generated, don't edit it. Thanks.
namespace AntChain\ATO\Models;

use AlibabaCloud\Tea\Model;

use AntChain\ATO\Models\ContractSignThirdSignerModel;

class ContractSignContext extends Model {
    protected $_name = [
        'signFlowTitle' => 'sign_flow_title',
        'signedRedirectUrl' => 'signed_redirect_url',
        'userIdType' => 'user_id_type',
        'userIdNumber' => 'user_id_number',
        'userName' => 'user_name',
        'userMobile' => 'user_mobile',
        'userEmail' => 'user_email',
        'userTag' => 'user_tag',
        'merchantIdNumber' => 'merchant_id_number',
        'merchantTag' => 'merchant_tag',
        'merchantSignOrder' => 'merchant_sign_order',
        'merchantName' => 'merchant_name',
        'thirdSigner' => 'third_signer',
        'templateList' => 'template_list',
    ];
    public function validate() {
        Model::validateRequired('signFlowTitle', $this->signFlowTitle, true);
        Model::validateRequired('userIdType', $this->userIdType, true);
        Model::validateRequired('userIdNumber', $this->userIdNumber, true);
        Model::validateRequired('userName', $this->userName, true);
        Model::validateRequired('userMobile', $this->userMobile, true);
        Model::validateRequired('userTag', $this->userTag, true);
        Model::validateRequired('merchantIdNumber', $this->merchantIdNumber, true);
        Model::validateRequired('merchantTag', $this->merchantTag, true);
        Model::validateRequired('templateList', $this->templateList, true);
    }
    public function toMap() {
        $res = [];
        if (null !== $this->signFlowTitle) {
            $res['sign_flow_title'] = $this->signFlowTitle;
        }
        if (null !== $this->signedRedirectUrl) {
            $res['signed_redirect_url'] = $this->signedRedirectUrl;
        }
        if (null !== $this->userIdType) {
            $res['user_id_type'] = $this->userIdType;
        }
        if (null !== $this->userIdNumber) {
            $res['user_id_number'] = $this->userIdNumber;
        }
        if (null !== $this->userName) {
            $res['user_name'] = $this->userName;
        }
        if (null !== $this->userMobile) {
            $res['user_mobile'] = $this->userMobile;
        }
        if (null !== $this->userEmail) {
            $res['user_email'] = $this->userEmail;
        }
        if (null !== $this->userTag) {
            $res['user_tag'] = $this->userTag;
        }
        if (null !== $this->merchantIdNumber) {
            $res['merchant_id_number'] = $this->merchantIdNumber;
        }
        if (null !== $this->merchantTag) {
            $res['merchant_tag'] = $this->merchantTag;
        }
        if (null !== $this->merchantSignOrder) {
            $res['merchant_sign_order'] = $this->merchantSignOrder;
        }
        if (null !== $this->merchantName) {
            $res['merchant_name'] = $this->merchantName;
        }
        if (null !== $this->thirdSigner) {
            $res['third_signer'] = [];
            if(null !== $this->thirdSigner && is_array($this->thirdSigner)){
                $n = 0;
                foreach($this->thirdSigner as $item){
                    $res['third_signer'][$n++] = null !== $item ? $item->toMap() : $item;
                }
            }
        }
        if (null !== $this->templateList) {
            $res['template_list'] = $this->templateList;
        }
        return $res;
    }
    /**
     * @param array $map
     * @return ContractSignContext
     */
    public static function fromMap($map = []) {
        $model = new self();
        if(isset($map['sign_flow_title'])){
            $model->signFlowTitle = $map['sign_flow_title'];
        }
        if(isset($map['signed_redirect_url'])){
            $model->signedRedirectUrl = $map['signed_redirect_url'];
        }
        if(isset($map['user_id_type'])){
            $model->userIdType = $map['user_id_type'];
        }
        if(isset($map['user_id_number'])){
            $model->userIdNumber = $map['user_id_number'];
        }
        if(isset($map['user_name'])){
            $model->userName = $map['user_name'];
        }
        if(isset($map['user_mobile'])){
            $model->userMobile = $map['user_mobile'];
        }
        if(isset($map['user_email'])){
            $model->userEmail = $map['user_email'];
        }
        if(isset($map['user_tag'])){
            $model->userTag = $map['user_tag'];
        }
        if(isset($map['merchant_id_number'])){
            $model->merchantIdNumber = $map['merchant_id_number'];
        }
        if(isset($map['merchant_tag'])){
            $model->merchantTag = $map['merchant_tag'];
        }
        if(isset($map['merchant_sign_order'])){
            $model->merchantSignOrder = $map['merchant_sign_order'];
        }
        if(isset($map['merchant_name'])){
            $model->merchantName = $map['merchant_name'];
        }
        if(isset($map['third_signer'])){
            if(!empty($map['third_signer'])){
                $model->thirdSigner = [];
                $n = 0;
                foreach($map['third_signer'] as $item) {
                    $model->thirdSigner[$n++] = null !== $item ? ContractSignThirdSignerModel::fromMap($item) : $item;
                }
            }
        }
        if(isset($map['template_list'])){
            $model->templateList = $map['template_list'];
        }
        return $model;
    }
    // 合同名称
    /**
     * @example 测试合同
     * @var string
     */
    public $signFlowTitle;

    // 合同签署完成回跳地址
    /**
     * @example https://m.taobao.com/rental/confirm?orderId=2026111200012345
     * @var string
     */
    public $signedRedirectUrl;

    // 承租人证件类型, CRED_PSN_CH_IDCARD
    /**
     * @example CRED_PSN_CH_IDCARD
     * @var string
     */
    public $userIdType;

    // 承租人证件号
    /**
     * @example 362202200000000000
     * @var string
     */
    public $userIdNumber;

    // 承租人姓名
    /**
     * @example 张三
     * @var string
     */
    public $userName;

    // 承租人手机号
    /**
     * @example 13361610000
     * @var string
     */
    public $userMobile;

    // 承租人 email
    /**
     * @example justemail@email
     * @var string
     */
    public $userEmail;

    // 承租人签章位标签
    /**
     * @example jiafang
     * @var string
     */
    public $userTag;

    // 商户企业证件号（统一社会信用代码）
    /**
     * @example 91301010101010101A
     * @var string
     */
    public $merchantIdNumber;

    // 商户企业签章位标签
    /**
     * @example yifang
     * @var string
     */
    public $merchantTag;

    // 落章顺序
    /**
     * @example 0
     * @var int
     */
    public $merchantSignOrder;

    // 商户名称
    /**
     * @example 测试公司
     * @var string
     */
    public $merchantName;

    // 三方企业信息
    /**
     * @example {}
     * @var ContractSignThirdSignerModel[]
     */
    public $thirdSigner;

    // 签署的电子合同模板信息，JSONArray格式
    // 说明：
    // templateId：配置的模板id
    // templateArgs：模板配置，其中key=模板文本域中配置的名称
    // value=需要填充的值
    // 例如：
    // 模板f28038577d664015bfc1034c4a125121中的一个文本域字段叫textA，需要替换成“测试值”，则传入
    // [{"templateId":"f28038577d664015bfc1034c4a125121","templateArgs":{"textA":"测试值"}}]
    /**
     * @example [{"templateId":"f28038577d664015bfc1034c4a125121","templateArgs":{"textA":"测试值"}}]
     * @var string
     */
    public $templateList;

}
