@echo off
REM ============================================
REM Destroy all AWS resources (cleanup)
REM Run this when you're done testing to avoid charges
REM ============================================

set STACK_NAME=review-intelligence-dev
set REGION=us-east-1

echo ⚠️  This will DELETE all AWS resources for the Review Intelligence Platform.
echo     Stack: %STACK_NAME%
echo.
set /p CONFIRM="Are you sure? (yes/no): "
if /i not "%CONFIRM%"=="yes" (
    echo Cancelled.
    exit /b 0
)

echo.
echo 🗑️  Emptying S3 buckets (required before deletion)...

for /f "tokens=*" %%i in ('aws cloudformation describe-stack-resources --stack-name %STACK_NAME% --region %REGION% --query "StackResources[?ResourceType==`AWS::S3::Bucket`].PhysicalResourceId" --output text') do (
    echo    Emptying: %%i
    aws s3 rm s3://%%i --recursive --region %REGION% 2>nul
)

echo.
echo 🗑️  Deleting CloudFormation stack...
aws cloudformation delete-stack --stack-name %STACK_NAME% --region %REGION%

echo Waiting for deletion...
aws cloudformation wait stack-delete-complete --stack-name %STACK_NAME% --region %REGION%

echo.
echo ✅ All resources deleted. No ongoing charges.
